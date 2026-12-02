# Session State & Handoff

## Current baseline

- ModHub runs as a native Wails app and a local web app. Use [architecture-map.md](architecture-map.md) and [known-issues.md](known-issues.md) for module paths and hotspots.
- The previous application baseline is `35c35ed`, including modpack update rollback, web archive transfers, Java discovery, and the launcher audit fixes.

## Latest work

- Web mode refreshes download queue, Java state, and profile mods via visibility-aware polling; desktop modpack import refresh uses the instance ID. Batch mod updates prevent duplicate submissions and report partial results.

- Download attempts now wait for worker cleanup before retry/resume, validate ranged responses and expected size, and serialize cancellation with final replacement. Expected size persists separately; checksum-less partials without a current strong ETag restart safely.

- Modpack import now preserves targets on backup failure, commits pack metadata and inventory atomically, cancels imports on shutdown, and retains terminal progress for desktop/web; already written files remain after cancellation or database errors.

- The `clarify-task` skill prepares a faithful working brief for ambiguous or multi-part requests and handoffs; straightforward requests proceed directly.

- The context pack resolves both modpack dialogs. Use `--symbol <name>` for declaration and test locations. For `BuildLaunchSpec`, the symbol pack was 285 bytes versus 2,169 for the launcher outline capped at 2,200 bytes.
- Codex uses the root and module `AGENTS.md` rules, `$modhub-task`, and four role definitions in `.codex/agents/`. `smart-check --quiet` validates the project workflow and role definitions in CI.
- New Codex sessions in ModHub default to GPT-6.1 Terra as coordinator. Quick and low-risk work stays on Terra; substantive or high-risk analysis/implementation is delegated to the GPT-6.2 Sol `developer` role. Terra owns integration, verification, and Git operations.
- Launcher triage lives in `debugging-testing`, and the desktop/web smoke recipe lives in `modhub-qa`. Release preflight checks desktop and Windows metadata at version `0.9.0`, builds a temporary executable and exercises its web startup.
- The instance detail view now exposes version/loader management through the existing installer wizard, including version verification and activation. Creating a profile opens this setup screen, and Play routes unprepared profiles there instead of attempting launch.
- Install progress now syncs from the backend queue in desktop and web modes. Revision guards prevent delayed queue reads from restoring completed installs; cancel errors and completion states are surfaced.
- Installed mods now use a compact icon card with readable status and size; the shared ModHub mark is shown in the navigation rail and app chrome. `build/appicon.png`, Windows ICOs and tray icon share one visual, while direct Go builds embed the ICO resource through `scripts/dev/set-exe-icon.ps1`.
- Installed mod rows now read Fabric, Quilt, Forge and NeoForge display metadata and safe embedded PNG/JPEG icons from each JAR. Clicking the name opens local mod details; unknown files use the placeholder. Single and bulk mod deletion use inline confirmation controls.

- Restored the original monochrome branding across SVG, PNG, Windows and tray icons. Direct Go builds stage the executable before embedding its icon and replacing the final file; resource failures now report the captured Win32 error code.

- Profile mods, resource packs and shaders use exact Modrinth SHA-1 and configured CurseForge fingerprint matches to show catalog cards and open the shared catalog modal; unmatched files retain local details. Application source icons use the restored monochrome artwork.

## Verification and next action

- Previous model routing used `gpt-6-luna` for quick tasks and `gpt-6.2-sol` for substantive tasks; replaced on 2026-12-02 with Terra as the default coordinator and Sol delegated by complexity.
- 2026-12-02: Updated .codex/config.toml to default to gpt-6.1-terra; routing guidance now keeps routine work on Terra and delegates substantive/high-risk work to the gpt-6.2-sol developer role. Targeted smart-check and git diff --check passed. Codex CLI model-catalog discovery could not run in this shell because the CLI could not find a home directory.
- Codex strict config and app-server discovery passed. Codex loaded 22 repository skills, applied a limit of three simultaneous subagent threads, and used `$modhub-task` in a read-only CLI session to locate `BuildLaunchSpec`. Toolkit tests, full Go tests, and the frontend build passed after migration.
- Windows release preflight passed at `0.9.0`: toolkit regression tests, full Go tests, `go vet`, frontend build, executable build, and packaged web smoke. The native WebView2 UI was outside this verification run.
- 2026-12-02: `node scripts/dev/smart-check.mjs --all --quiet` passed toolkit validation/regression tests, all Go tests, and the frontend TypeScript/Vite build after the instance version management and install-state changes. Native WebView2 UI smoke remains to be done.
- 2026-12-02: `node scripts/dev/release-preflight.mjs --version 0.9.0` passed version metadata, full checks, Windows executable build, and packaged web smoke (health, SQLite schema, embedded frontend). Native WebView2 UI smoke remains separate.
- 2026-12-02: Profile mod-card typecheck and production frontend build passed. Built a temporary Windows executable and verified the resource script embeds all seven icon sizes. Full Go tests were attempted but this sandbox reported unavailable DPAPI and a subprocess shutdown failure; `go test .` compiled the desktop package successfully.
- 2026-12-02: Full `node scripts/dev/smart-check.mjs --all --quiet` passed after rerunning with approved Go-cache access: toolkit checks, all Go tests, TypeScript and Vite production build. JAR metadata fixture tests also passed independently; native WebView2 interaction was not manually exercised.
- For the next release, run `node scripts/dev/release-preflight.mjs --version <version>` and verify the affected UI flow in WebView2 using a temporary data directory.
