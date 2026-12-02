---
name: modhub-task
description: Route ModHub tasks by scope and risk, then coordinate analysis, implementation, review, and verification as needed.
---

# ModHub task

For ambiguous, informal, or multi-part requests, use [$clarify-task](../clarify-task/SKILL.md) to prepare a concise working brief. Handle straightforward requests directly.

1. Establish the outcome and classify the task by scope and risk. Perform the work in the current chat using its selected model. Do not spawn subagents or switch models unless the user explicitly requests it.
2. Use the [architecture map](../../memory/architecture-map.md) or `node scripts/dev/context-pack.mjs --task <domain>` to find relevant files. Add `--symbol <name>` for a known entry point.
3. For implementation, check Git status and use a checkpoint before broad refactors. Inspect and implement the requested work directly. For a question or plan, use read-only inspection.
4. Run `git diff --check` and `node scripts/dev/smart-check.mjs --quiet <changed-files>`. Reuse a completed check if it covers the same command, files, and contents. Review cross-module contracts, SQLite changes, and security-sensitive changes before the final pass. Rerun the affected checks after edits.
5. After review and fixes, run `node scripts/dev/smart-check.mjs --all --quiet` once. The [$release-preflight](../release-preflight/SKILL.md) workflow includes that pass for release work. Update [session state](../../memory/session-state.md) with meaningful handoff details. The current agent owns the final diff, Git operations, and report of checks and skips.
