---
name: test
description: >-
  Slash-command workflow (/test): Run smart targeted checks or full backend Go
  tests and frontend TypeScript/Vite build verification for ModHub.
---

# /test

1. Determine scope via `node scripts/dev/change-summary.mjs`.
2. For focused verification, run `node scripts/dev/smart-check.mjs --quiet <changed-files>`. Use `--build` for a targeted production frontend build.
3. For final full verification, use `node scripts/dev/smart-check.mjs --all --quiet`. If a full pass is the task, run it directly.
4. Report the commands, pass/fail/skip results, and actionable error lines.
