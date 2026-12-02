---
name: checkpoint
description: Create a ModHub workspace checkpoint and summarize changes.
---

# Workspace checkpoint

1. Run `node scripts/dev/git-checkpoint.mjs "<short-label>"`.
2. Run `node scripts/dev/change-summary.mjs` to inspect the delta since the prior checkpoint.
3. Confirm `.modhub-dev/checkpoints/latest.json` was updated without touching `data/` runtime secrets.
