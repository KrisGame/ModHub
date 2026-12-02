package downloads

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"modhub/internal/events"
)

func waitForDownload(t *testing.T, mgr *Manager, id string) TaskView {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	view, err := mgr.Wait(ctx, id)
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	return view
}

func awaitSignal(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for worker")
	}
}

func TestRestartWaitsForStoppedWorker(t *testing.T) {
	for _, operation := range []string{"resume", "retry"} {
		t.Run(operation, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte("downloaded"))
			}))
			t.Cleanup(srv.Close)
			mgr, _, bus, dir := newTestManager(t, srv, 2)
			workerStarted, releaseWorker := make(chan struct{}), make(chan struct{})
			var once sync.Once
			release := sync.OnceFunc(func() { close(releaseWorker) })
			t.Cleanup(release)
			bus.Subscribe(events.EventDownloadStatus, func(ev events.Event) {
				if ev.Payload.(TaskView).Status != StatusDownloading {
					return
				}
				once.Do(func() { close(workerStarted); <-releaseWorker })
			})
			dest := filepath.Join(dir, "target.bin")
			view, err := mgr.Enqueue(DownloadRequest{URL: srv.URL, DestPath: dest})
			if err != nil {
				t.Fatal(err)
			}
			awaitSignal(t, workerStarted)
			if operation == "resume" {
				if _, err := mgr.Pause(view.ID); err != nil {
					t.Fatal(err)
				}
				_, err = mgr.Resume(view.ID)
			} else {
				if _, err := mgr.Cancel(view.ID); err != nil {
					t.Fatal(err)
				}
				if err := mgr.Remove(view.ID); err == nil {
					t.Fatal("Remove released destination owned by stopped worker")
				}
				_, err = mgr.Retry(view.ID)
			}
			if err != nil {
				t.Fatal(err)
			}
			if current, _ := mgr.GetTask(view.ID); current.Status != StatusQueued {
				t.Fatalf("status before prior worker exits = %s", current.Status)
			}
			release()
			if result := waitForDownload(t, mgr, view.ID); result.Status != StatusCompleted {
				t.Fatalf("restarted download: %+v", result)
			}
		})
	}
}

func TestCancelAtVerificationPreservesDestination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("new bytes"))
	}))
	t.Cleanup(srv.Close)
	mgr, _, bus, dir := newTestManager(t, srv, 1)
	dest := filepath.Join(dir, "target.bin")
	if err := os.WriteFile(dest, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	cancelled := make(chan error, 1)
	bus.Subscribe(events.EventDownloadStatus, func(ev events.Event) {
		v := ev.Payload.(TaskView)
		if v.Status == StatusVerifying {
			_, err := mgr.Cancel(v.ID)
			cancelled <- err
		}
	})
	v, err := mgr.Enqueue(DownloadRequest{
		URL: srv.URL, DestPath: dest, ChecksumAlgo: ChecksumSHA256, ChecksumValue: sha256Hex([]byte("new bytes")),
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-cancelled:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("verification did not start")
	}
	mgr.wg.Wait()
	if result := waitForDownload(t, mgr, v.ID); result.Status != StatusCancelled {
		t.Fatalf("cancelled download: %+v", result)
	}
	if got, err := os.ReadFile(dest); err != nil || string(got) != "original" {
		t.Fatalf("destination = %q, %v", got, err)
	}
	if _, err := os.Stat(dest + ".mhpart"); !os.IsNotExist(err) {
		t.Fatalf("cancelled partial remains: %v", err)
	}
}

func TestInvalidResumeRestartsWithoutMixingFiles(t *testing.T) {
	for _, scenario := range []string{"wrong offset", "changed ETag"} {
		t.Run(scenario, func(t *testing.T) {
			const original = "old bytes"
			const replacement = "new bytes"
			var requests atomic.Int32
			var ifRangeOK atomic.Bool
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("ETag", `"old"`)
				switch requests.Add(1) {
				case 1:
					w.Header().Set("Content-Length", strconv.Itoa(len(original)))
					_, _ = w.Write([]byte(original[:3]))
				case 2:
					ifRangeOK.Store(r.Header.Get("If-Range") == `"old"` && r.Header.Get("Range") == "bytes=3-")
					offset := 3
					if scenario == "wrong offset" {
						offset = 2
					} else {
						w.Header().Set("ETag", `"new"`)
					}
					w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", offset, len(replacement)-1, len(replacement)))
					w.WriteHeader(http.StatusPartialContent)
					_, _ = w.Write([]byte(replacement[offset:]))
				default:
					if r.Header.Get("Range") != "" {
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					w.Header().Set("ETag", `"new"`)
					_, _ = w.Write([]byte(replacement))
				}
			}))
			t.Cleanup(srv.Close)
			mgr, _, _, dir := newTestManager(t, srv, 1)
			dest := filepath.Join(dir, "target.bin")
			v, err := mgr.Enqueue(DownloadRequest{URL: srv.URL, DestPath: dest, ExpectedSize: int64(len(original)), MaxRetries: 1})
			if err != nil {
				t.Fatal(err)
			}
			if result := waitForDownload(t, mgr, v.ID); result.Status != StatusCompleted {
				t.Fatalf("restarted download: %+v", result)
			}
			if !ifRangeOK.Load() || requests.Load() != 3 {
				t.Fatalf("expected conditional resume then full request, got If-Range=%t, requests=%d", ifRangeOK.Load(), requests.Load())
			}
			if got, err := os.ReadFile(dest); err != nil || string(got) != replacement {
				t.Fatalf("destination = %q, %v", got, err)
			}
		})
	}
}

func TestServerLengthDoesNotReplaceExpectedSize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("short"))
	}))
	t.Cleanup(srv.Close)
	mgr, _, _, dir := newTestManager(t, srv, 1)
	dest := filepath.Join(dir, "target.bin")
	v, err := mgr.Enqueue(DownloadRequest{URL: srv.URL, DestPath: dest, ExpectedSize: 8})
	if err != nil {
		t.Fatal(err)
	}
	if result := waitForDownload(t, mgr, v.ID); result.Status != StatusError || result.TotalBytes != 8 || !strings.Contains(result.Error, "ожидалось 8") {
		t.Fatalf("wrong-sized download: %+v", result)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("wrong-sized destination exists: %v", err)
	}
}
