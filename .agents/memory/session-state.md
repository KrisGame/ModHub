# Session State & Handoff

## Current baseline

- ModHub runs as a native Wails app and a local web app. Use [architecture-map.md](architecture-map.md) and [known-issues.md](known-issues.md) for module paths and hotspots.
- The previous application baseline is `35c35ed`, including modpack update rollback, web archive transfers, Java discovery, and the launcher audit fixes.

## Latest work

- The context pack resolves both modpack dialogs. Use `--symbol <name>` for declaration and test locations. For `BuildLaunchSpec`, the symbol pack was 285 bytes versus 2,169 for the launcher outline capped at 2,200 bytes.
- `smart-check --quiet` validates the context manifest and OpenCode definitions. CI includes the toolkit checks. OpenCode keeps small changes in one agent and runs full verification after edits and review.
- Launcher triage lives in `debugging-testing`, and the desktop/web smoke recipe lives in `modhub-qa`. Release preflight checks desktop and Windows metadata at version `0.9.0`, builds a temporary executable and exercises its web startup.

## Verification and next action

- Windows release preflight passed at `0.9.0`: toolkit regression tests, full Go tests, `go vet`, frontend build, executable build, and packaged web smoke. The native WebView2 UI was outside this verification run.
- For the next release, run `node scripts/dev/release-preflight.mjs --version <version>` and verify the affected UI flow in WebView2 using a temporary data directory.
