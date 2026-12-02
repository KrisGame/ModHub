---
name: modhub-task
description: Run the ModHub development workflow for a substantive change, from scoped context through implementation, independent review when needed, and final verification.
---

# ModHub task

1. Establish the requested outcome. For analysis and plans, gather the relevant context and answer directly. For implementation, check Git status and follow the repository rules.
2. Read the [architecture map](../../memory/architecture-map.md) or run `node scripts/dev/context-pack.mjs --task <domain>`. Add `--symbol <name>` for a known entry point. Read the matching domain skill and the relevant code ranges. Check the [known hotspots](../../memory/known-issues.md) when touched.
3. Keep routine edits in the current Codex conversation. Use a checkpoint before broad refactors. For a genuinely distinct track and when subagents are available, use `architect` for cross-module design, `developer` for isolated implementation, `reviewer` for independent review, or `qa-engineer` for isolated verification. Pass the goal, constraints, paths, and relevant hunks or errors. Keep write scopes disjoint.
4. Run `git diff --check` and `node scripts/dev/smart-check.mjs --quiet <changed-files>`. Reuse a completed check if it covers the same command, files, and contents. Review cross-module contracts, SQLite changes, and security-sensitive changes before the final pass. Rerun the affected checks after edits.
5. After review and fixes, run `node scripts/dev/smart-check.mjs --all --quiet` once. The [$release-preflight](../release-preflight/SKILL.md) workflow includes that pass for release work. Update [session state](../../memory/session-state.md) with meaningful handoff details. The current agent owns the final diff, Git operations, and report of checks and skips.
