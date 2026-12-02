# ModHub Multi-Agent Roles

Keep routine edits (1-3 files) single-agent; use these role specs only for parallel work or independent architecture, review, or QA.

- **OpenCode:** `.opencode/agents/` registers these four roles as subagents by file name. `.opencode/commands/` provides workflows such as `/review`, `/test`, and `/release-preflight`. OpenCode discovers the original skills in `.agents/skills/`.
- **OpenCode pipeline:** `/modhub-task <task>` uses the global `modhub-orchestrator` for triage and small edits. Larger tasks can use the configured architect, developer and reviewer for distinct tracks. The full Go/frontend check runs after review and fixes.
- **Antigravity:** loads these role specs when spawning subagents via `define_subagent` + `invoke_subagent`.

| Role | File | Suggested Subagent Settings | Use When |
| :--- | :--- | :--- | :--- |
| **Architect** | `architect.md` | `EnableWriteTools: false` | Multi-package changes, schema/API design, refactoring `App.tsx`/`router.go` |
| **Developer** | `developer.md` | `EnableWriteTools: true` | Isolated backend or frontend track running alongside another track |
| **Reviewer** | `reviewer.md` | `EnableWriteTools: false` | Independent diff review, regression & security audit before completion |
| **QA Engineer** | `qa-engineer.md` | `EnableWriteTools: true` | Running checks, reproduction tests, desktop/web edge-case verification |
