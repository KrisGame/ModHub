---
name: release-preflight
description: Verify ModHub release metadata, Windows executable build, and packaged web startup before a release.
---

# ModHub release preflight

1. On Windows with Go and frontend dependencies installed, run `node scripts/dev/release-preflight.mjs --version <expected-version>` from the repo root. It checks version metadata, runs the full checks, builds a temporary Windows executable, and verifies health, SQLite and embedded assets on loopback.
2. Use `--version-only` for a fast metadata check on any OS. Compare the version with the intended release version. The app version comes from `AppVersion` in the desktop bridge.
3. Use the desktop/web smoke recipe in [modhub-qa](../modhub-qa/SKILL.md) for native WebView2 and the user flows affected by the release. Report the automated result and native result separately. Create or publish release artifacts only when requested.
