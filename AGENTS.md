# ModHub Workspace Rules

ModHub is a hybrid desktop and web Minecraft launcher. The backend uses Go 1.22, Wails v2, chi, and SQLite. The frontend uses React 18, TypeScript 5.7, and Vite 6.

## Codex Workflow

- The current Codex chat owns the task. New ModHub sessions default to GPT-6 Luna for quick questions and low-risk, local edits.
- For substantive work, follow `$modhub-task` and delegate the core analysis or implementation to the GPT-6.2 Sol `developer` role, unless the current chat is already using Sol. Treat cross-module contracts, migrations, and security-sensitive or hard-to-reproduce regressions as substantive. Use the other roles only for distinct work.
- For analysis and plans, use read-only inspection. For changes, the current agent owns verification and Git operations.

## Token & Context Discipline
- **Map before reading**: Read `.agents/memory/architecture-map.md` or run `node scripts/dev/context-pack.mjs --task <domain>` before searching directories.
- **No blind full-file reads**: Locate symbols first (`findstr` / `rg`) and read bounded line ranges (`<=150` lines) unless a file is tiny.
- **Never ingest heavy/secret paths**: Skip `node_modules/`, `backend/webdist/`, `frontend/dist/`, `.modhub-dev/`, `modhub.exe`, and `data/config.json` (contains runtime settings/keys).
- **Compact output**: Give concise engineering answers and actionable diffs. Do not repeat file contents back to the user.
- **Selective verification**: Run `node scripts/dev/smart-check.mjs --quiet <changed-files>` for targeted checks. Reuse matching successful results and run the full suite once after final edits and review.
- **Git commit & push**: Once final verification passes cleanly, automatically stage (`git add -A`), commit with a concise message, and push to `origin/main` unless the user specifies otherwise.
- **Session continuity**: After a change or an implementation milestone, update `.agents/memory/session-state.md` and record durable changes in `decisions.md` or `known-issues.md` as applicable. Keep credentials out of these files.

## QOL Dev Scripts (`scripts/dev/`)
- `node scripts/dev/project-map.mjs` — refresh/print compact repo structure & dependency map
- `node scripts/dev/context-pack.mjs --task <topic> [--symbol <name>]` — list scoped files or locate a declaration and related tests
- `node scripts/dev/smart-check.mjs --quiet [files...]` — run targeted Go, TypeScript and toolkit checks with compact output
- `node scripts/dev/release-preflight.mjs --version <version>` — verify release metadata, Windows build and packaged web startup
- `node scripts/dev/git-checkpoint.mjs [label]` — create safe checkpoint (Git or `.modhub-dev/checkpoints/` snapshot)
- `node scripts/dev/change-summary.mjs` — diff summary since last checkpoint
- `node scripts/dev/token-report.mjs` — audit `.agents/` context/token budget
- `node scripts/dev/cleanup.mjs` — dry-run scan for temp artifacts (`--confirm` required to delete)
