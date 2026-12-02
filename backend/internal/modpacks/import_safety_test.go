package modpacks

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"modhub/internal/domain"
	"modhub/internal/downloads"
	"modhub/internal/events"
	"modhub/internal/instances"
)

func TestImportBackupFailurePreservesExistingFiles(t *testing.T) {
	mgr, instMgr, db, dir := setupTestModpackEnv(t, nil, "", nil)
	inst, err := instMgr.Create(instances.CreateInstanceRequest{Name: "Existing", MCVersion: "1.21.1"})
	if err != nil {
		t.Fatal(err)
	}

	// These components fit on Windows and POSIX filesystems, but their backup
	// names exceed the component limit. Both import paths must skip the write.
	modName := strings.Repeat("m", 236) + ".jar"
	overrideName := strings.Repeat("o", 235) + ".toml"
	modPath := filepath.Join(inst.GameDir, "mods", modName)
	overridePath := filepath.Join(inst.GameDir, "config", overrideName)
	for _, path := range []string{modPath, overridePath} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	archivePath := filepath.Join(dir, "pack.zip")
	writeTestZIP(t, archivePath, map[string][]byte{"override": []byte("replacement")})
	preview := ImportPreview{
		Name: "Pack", Format: FormatModHub, ResolvedArchivePath: archivePath,
		Files: []ModpackFilePlan{
			{RelPath: "mods/" + modName, Filename: modName, SourceKind: "download", Available: true, DownloadURLs: []string{"https://cdn.modrinth.com/replacement.jar"}},
			{RelPath: "config/" + overrideName, Filename: overrideName, SourceKind: "archive", Available: true, ArchiveEntry: "override"},
		},
	}
	mgr.previews["pack"] = cachedPreview{preview: preview, createdAt: time.Now()}
	result, err := mgr.ExecuteImportSync(context.Background(), ExecuteImportRequest{
		PreviewID: "pack", TargetInstanceID: inst.ID, ConflictPolicy: ConflictBackupAndOverwrite,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "partial" || len(result.FailedFiles) != 2 {
		t.Fatalf("expected two backup errors, got %+v", result)
	}
	for _, failure := range result.FailedFiles {
		if !strings.Contains(failure, "резервную копию") {
			t.Fatalf("unexpected failure: %s", failure)
		}
	}
	if tasks := mgr.dlMgr.GetSnapshot().Tasks; len(tasks) != 0 {
		t.Fatalf("download was queued after backup failure: %+v", tasks)
	}
	for _, path := range []string{modPath, overridePath} {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != "original" {
			t.Fatalf("original file changed: %s, %q, %v", path, data, err)
		}
	}
	files, err := db.ListModpackFiles(result.Modpack.ID)
	if err != nil || len(files) != 0 {
		t.Fatalf("skipped files must not enter inventory: %+v, %v", files, err)
	}
}

type failingImportStore struct {
	Store
	err error
}

func (s failingImportStore) CommitModpackImport(context.Context, domain.ModpackRecord, []domain.ModpackFileRecord) error {
	return s.err
}

func TestAsyncImportRetainsPersistenceError(t *testing.T) {
	mgr, instMgr, db, _ := setupTestModpackEnv(t, nil, "", nil)
	inst, err := instMgr.Create(instances.CreateInstanceRequest{Name: "Existing", MCVersion: "1.21.1"})
	if err != nil {
		t.Fatal(err)
	}
	writeErr := errors.New("database write failed")
	mgr.store = failingImportStore{Store: db, err: writeErr}
	mgr.previews["pack"] = cachedPreview{preview: ImportPreview{Name: "Pack", Format: FormatModHub}, createdAt: time.Now()}
	errEvents := make(chan ImportProgress, 1)
	completed := make(chan struct{}, 1)
	defer mgr.bus.Subscribe(events.EventModpackImportError, func(event events.Event) {
		errEvents <- event.Payload.(ImportProgress)
	})()
	defer mgr.bus.Subscribe(events.EventModpackImportCompleted, func(events.Event) {
		completed <- struct{}{}
	})()
	if err := mgr.ExecuteImportAsync(ExecuteImportRequest{PreviewID: "pack", TargetInstanceID: inst.ID}); err != nil {
		t.Fatal(err)
	}
	select {
	case progress := <-errEvents:
		if progress.Stage != "error" || progress.InstanceID != inst.ID || !strings.Contains(progress.Error, writeErr.Error()) {
			t.Fatalf("unexpected error event: %+v", progress)
		}
		if snap := mgr.GetActiveProgress(); snap == nil || *snap != progress {
			t.Fatalf("expected web snapshot to retain the terminal error: %+v", snap)
		}
	case <-completed:
		t.Fatal("import reported success after storage failure")
	case <-time.After(5 * time.Second):
		t.Fatal("import did not report its storage failure")
	}
}

func TestCloseCancelsImportWaitingForPausedDownload(t *testing.T) {
	started := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)
	mgr, instMgr, db, _ := setupTestModpackEnv(t, srv, "", nil)
	inst, err := instMgr.Create(instances.CreateInstanceRequest{Name: "Existing", MCVersion: "1.21.1"})
	if err != nil {
		t.Fatal(err)
	}
	mgr.previews["pack"] = cachedPreview{
		preview: ImportPreview{Name: "Pack", Format: FormatModHub, Files: []ModpackFilePlan{
			{RelPath: "mods/example.jar", Filename: "example.jar", SourceKind: "download", Available: true, DownloadURLs: []string{srv.URL}},
		}},
		createdAt: time.Now(),
	}
	req := ExecuteImportRequest{PreviewID: "pack", TargetInstanceID: inst.ID}
	if err := mgr.ExecuteImportAsync(req); err != nil {
		t.Fatal(err)
	}
	if snap := mgr.GetActiveProgress(); snap == nil || snap.ModpackID == "" {
		t.Fatalf("missing snapshot immediately after accepting import: %+v", snap)
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("download did not start")
	}
	if err := mgr.ExecuteImportAsync(req); !errors.Is(err, ErrImportInProgress) {
		t.Fatalf("concurrent import was not rejected: %v", err)
	}
	tasks := mgr.dlMgr.GetSnapshot().Tasks
	if len(tasks) != 1 {
		t.Fatalf("expected one task, got %+v", tasks)
	}
	if task, err := mgr.dlMgr.Pause(tasks[0].ID); err != nil || task.Status != downloads.StatusPaused {
		t.Fatalf("pause download: %+v, %v", task, err)
	}
	closed := make(chan struct{})
	go func() {
		mgr.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		// Unblock the import so cleanup does not hang if this regresses.
		_, _ = mgr.dlMgr.Cancel(tasks[0].ID)
		t.Fatal("manager did not close while download was paused")
	}
	if task, err := mgr.dlMgr.GetTask(tasks[0].ID); err != nil || task.Status != downloads.StatusCancelled {
		t.Fatalf("expected queued work to be cancelled: %+v, %v", task, err)
	}
	if snap := mgr.GetActiveProgress(); snap == nil || snap.Stage != "error" || snap.Error != context.Canceled.Error() {
		t.Fatalf("expected terminal cancellation snapshot, got %+v", snap)
	}
	if records, err := db.ListModpacks(); err != nil || len(records) != 0 {
		t.Fatalf("cancelled import was persisted: %+v, %v", records, err)
	}
	if err := mgr.ExecuteImportAsync(req); !errors.Is(err, context.Canceled) {
		t.Fatalf("import accepted after shutdown: %v", err)
	}
}
