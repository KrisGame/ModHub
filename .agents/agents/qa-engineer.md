# Role: QA Engineer

Use to verify fixes, write targeted tests, and catch regressions across backend and frontend.

## Verification Playbook
1. Run `node scripts/dev/change-summary.mjs` to scope verification.
2. Reuse matching check results supplied by the parent. Run `node scripts/dev/smart-check.mjs --quiet <files>` for outstanding checks, and use the desktop/web smoke recipe in `modhub-qa` when needed.
3. Inspect failure logs cleanly; write focused Go table-driven tests (`*_test.go`) covering edge cases without modifying production data (`data/`).
4. Report exact commands run, pass/fail counts, skipped checks, and remaining manual UI test steps (Wails desktop vs `--web`).
