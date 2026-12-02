---
name: compact-context
description: Trim stale ModHub session notes, keep a concise handoff, and audit the repository context footprint.
---

# Compact context

1. Run `node scripts/dev/token-report.mjs` for a file-size estimate of context. For a repeated task, compare context-pack bytes, commands run and subagent calls against the same task and revision.
2. Rewrite `.agents/memory/session-state.md` around the current baseline, verified checks, open issues and next action. Link to the relevant code or commit. Keep credentials and full logs out of memory.
3. Record durable decisions in `decisions.md` and recurring issues in `known-issues.md` when applicable. Recommend `/compact` if the active chat has grown long.
