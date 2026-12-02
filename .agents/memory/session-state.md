# Session State & Handoff

## Current baseline

- ModHub runs as a native Wails app and a local web app. Use [architecture-map.md](architecture-map.md) and [known-issues.md](known-issues.md) for module paths and hotspots.
- The previous application baseline is `35c35ed`, including modpack update rollback, web archive transfers, Java discovery, and the launcher audit fixes.

## Latest work

- The context pack resolves both modpack dialogs. Use `--symbol <name>` for declaration and test locations. For `BuildLaunchSpec`, the symbol pack was 285 bytes versus 2,169 for the launcher outline capped at 2,200 bytes.
- Codex uses the root and module `AGENTS.md` rules, `$modhub-task`, and four role definitions in `.codex/agents/`. `smart-check --quiet` validates the project workflow and role definitions in CI.
- Launcher triage lives in `debugging-testing`, and the desktop/web smoke recipe lives in `modhub-qa`. Release preflight checks desktop and Windows metadata at version `0.9.0`, builds a temporary executable and exercises its web startup.

## Verification and next action

- Codex strict config and app-server discovery passed. Codex loaded 22 repository skills, applied a limit of three simultaneous subagent threads, and used `$modhub-task` in a read-only CLI session to locate `BuildLaunchSpec`. Toolkit tests, full Go tests, and the frontend build passed after migration.
- Windows release preflight passed at `0.9.0`: toolkit regression tests, full Go tests, `go vet`, frontend build, executable build, and packaged web smoke. The native WebView2 UI was outside this verification run.
- For the next release, run `node scripts/dev/release-preflight.mjs --version <version>` and verify the affected UI flow in WebView2 using a temporary data directory.
