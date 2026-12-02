---
name: architecture
description: Analyze ModHub module boundaries, Wails/HTTP API contracts, and architectural impact before major changes.
---

# Architecture

1. Read the [architecture map](../../memory/architecture-map.md) and [decisions](../../memory/decisions.md). Use the Codex `architect` role when the work needs an independent design pass.
2. Load targeted domain files via `node scripts/dev/context-pack.mjs --task <domain>`.
3. Map affected Go packages (`backend/internal/*`), transport bindings (`httpapi/router.go` & `desktop/bridge.go`), and TypeScript callers (`bridge.ts`, `types.ts`, `hooks/`).
4. Produce a concise boundary & data-flow diagram + contract impact summary before any edits.
