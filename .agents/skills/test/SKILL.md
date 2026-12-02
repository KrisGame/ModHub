---
name: test
description: Run focused or full ModHub Go, TypeScript, Vite, and toolkit verification.
---

# Run verification

1. Determine scope via `node scripts/dev/change-summary.mjs`.
2. For focused verification, run `node scripts/dev/smart-check.mjs --quiet <changed-files>`. Use `--build` for a targeted production frontend build.
3. For final full verification, use `node scripts/dev/smart-check.mjs --all --quiet`. If a full pass is the task, run it directly.
4. Report the commands, pass/fail/skip results, and actionable error lines.
