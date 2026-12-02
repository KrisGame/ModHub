---
name: modhub-qa
description: >-
  Execute ModHub verification across Go packages, TypeScript/Vite builds,
  launcher preflight/crash diagnostics, and desktop/web runtime parity checks.
---

# ModHub QA Verification Skill

## When to Use
Use when verifying ModHub changes, testing profile creation/launch flows, checking crash diagnosis, or validating release readiness.

## Verification Sequence
1. Inspect delta: `node scripts/dev/change-summary.mjs`.
2. Run `node scripts/dev/smart-check.mjs --quiet <changed-files>` for focused checks. Use `--all --quiet` once for the full check when required by the workflow.
3. For a Windows release, use the [release preflight](../release-preflight/SKILL.md), which includes the full check and packaged web smoke.

## Desktop/web smoke

1. Use a temporary `MODHUB_DATA_DIR` with a disposable profile. Run the same touched action in native Wails and in `--web`. Use a free `PORT` for the web process and set `NO_BROWSER=1` and `NO_TRAY=1` for a scripted launch.
2. Check the user-visible outcome and persisted state after a reload or restart. For packs, import a test archive and confirm export through the native picker or browser download. For downloads, check progress and terminal state. For launch, check preflight, console output and process status.
3. Record an independent pass, failure or skip for each mode and identify any transport-specific mismatch. An HTTP health check covers packaged web startup. Native confirmation requires an actual WebView2 window.
