---
name: modhub-task
description: Route ModHub tasks by scope and risk, then coordinate analysis, implementation, review, and verification as needed.
---

# ModHub task

For ambiguous, informal, or multi-part requests, use [$clarify-task](../clarify-task/SKILL.md) to prepare a concise working brief before routing or delegation. Handle straightforward requests directly.

1. Establish the outcome and classify the task by scope and risk. New ModHub sessions default to GPT-6.1 Terra, which coordinates every task. Quick questions, bounded investigation, and small low-risk edits stay on Terra. Cross-module changes, API or storage contract changes, migrations, security-sensitive work, concurrency/lifecycle changes, broad refactors, and unclear high-impact regressions are substantive. Increase the scope if inspection reveals one of those conditions.
2. Use the [architecture map](../../memory/architecture-map.md) or `node scripts/dev/context-pack.mjs --task <domain>` when you need to find relevant files. Add `--symbol <name>` for a known entry point. For delegated work, gather only the context needed to scope the handoff and let the assigned role inspect the code.
3. For implementation, check Git status and use a checkpoint before broad refactors. For substantive work, keep Terra as coordinator and delegate the core analysis or implementation to the `developer` role on GPT-6.2 Sol without overriding its model. If the current chat is already on Sol, handle the core work directly. For a question or plan, give the role a read-only assignment, then return the result. Use `architect`, `reviewer`, or `qa-engineer` only for distinct work. Pass the goal, constraints, paths, and relevant excerpts. Keep write scopes disjoint. If delegation is unavailable, report the limitation and identify the model that handled the task. Do not delegate routine work solely to involve both models.
4. Run `git diff --check` and `node scripts/dev/smart-check.mjs --quiet <changed-files>`. Reuse a completed check if it covers the same command, files, and contents. Review cross-module contracts, SQLite changes, and security-sensitive changes before the final pass. Rerun the affected checks after edits.
5. After review and fixes, run `node scripts/dev/smart-check.mjs --all --quiet` once. The [$release-preflight](../release-preflight/SKILL.md) workflow includes that pass for release work. Update [session state](../../memory/session-state.md) with meaningful handoff details. The current agent owns the final diff, Git operations, and report of checks and skips.
