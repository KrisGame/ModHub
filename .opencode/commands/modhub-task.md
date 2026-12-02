---
description: Run the ModHub workflow with scoped context, targeted checks, and risk-based review.
agent: modhub-orchestrator
subagent: false
---

Execute the complete ModHub development pipeline for this request: $ARGUMENTS

## Pipeline

1. **Triage (Luna, current agent).** Treat `$ARGUMENTS` as the full user request. Restate the concrete outcome and non-goals internally. Classify scope as `small` (one to three files within one module), `cross-module` (multiple packages, frontend and backend, shared API/bridge/types, or database schema), `security` (OAuth, secrets, SSRF/network URL validation, archive extraction/path traversal, sanitization, or localhost API protection), or `analysis-only` (question, explanation, assessment, or plan without an explicit request to change files). Do not ask the user to write a prompt for the developer.
2. **Minimal context (Luna).** Run `node scripts/dev/context-pack.mjs --task <domain>`; add `--symbol <name>` when the entry point is known. Read the relevant ranges and consult `known-issues.md` for touched hotspots. Use the closest domain if no exact match exists.
3. **Plan (Luna).** For `analysis-only`, answer from scoped context without launching the implementation steps. For `small`, plan and implement in the current agent. For `cross-module` or `security`, use an architect only when there is a distinct planning track. Pass the affected paths and contracts and ask for the relevant risks and checks.
4. **Checkpoint.** Before implementation, run `node scripts/dev/git-checkpoint.mjs "before-modhub-task"`. Never reset, revert or overwrite existing user changes. If the checkpoint fails, inspect status and continue safely without destructive commands.
5. **Implement.** Use the current agent for small fixes. For a distinct implementation track, delegate once to the Sol `developer` with the exact writable scope. Ask for changed paths, any focused checks actually run, and remaining risks.
6. **Targeted verification.** The current agent owns `git diff --check` and `node scripts/dev/smart-check.mjs --quiet <changed-files>`. Reuse a successful child result if it covers the same command, file list, and unchanged content. Retry failed or affected checks after edits.
7. **Independent review.** Use the `reviewer` only for security, cross-module/API/schema changes, or consequential features. Pass the paths, relevant hunks, and check summaries. Fix verified findings and rerun only affected checks.
8. **Final verification.** Once edits and review fixes are complete, run `node scripts/dev/smart-check.mjs --all --quiet` once. For release work, the full release preflight includes this command. Report actual pass, failure, and skip outcomes.
9. **Finish.** Update `.agents/memory/session-state.md` for meaningful state/architecture changes, without secrets. Never stage pre-existing, untracked, ignored, generated, runtime, secret, or unrelated user changes. Follow project Git rules only when the intended diff is isolated and all relevant final checks pass: run `git add` on the explicit files you changed (never `git add -A`), inspect the staged diff, then commit with a concise Conventional Commit message and push to `origin/main`. If any check fails or any user changes overlap / cannot be confidently excluded, do not commit/push; report why and leave changes intact. Summarize outcome, changed scope, checks, review decision, and commit/push result briefly.

## Budget rules

- Use a single agent for routine 1–3 file changes and a short handoff for each distinct track on larger changes.
- Hand off the goal, constraints, paths and relevant hunks or error lines. Keep command output compact with `--quiet`; use full output to investigate failures.
- Apply this workflow to regular implementation requests as well as slash commands.
