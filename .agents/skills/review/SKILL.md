---
name: review
description: Review a ModHub diff for correctness, contract drift, security regressions, and missing tests.
---

# Review a change

1. Run `node scripts/dev/change-summary.mjs` to list every modified/added/deleted file and modified high-risk hotspots.
2. Inspect the changed files. For an independent pass, use the Codex `reviewer` role. Prioritize:
   - Go/TS contract & JSON tag alignment
   - Error propagation & context cancellation
   - Secret/security invariants (`oauth.go`, `vault.go`, `sanitize.go`, `urlsecurity.go`)
   - Duplicate code or bloated additions to `App.tsx` / `router.go`
3. Use verification results supplied with the diff. Run a focused check when needed to verify a finding. Report findings by severity (`HIGH` / `MEDIUM` / `LOW`).
