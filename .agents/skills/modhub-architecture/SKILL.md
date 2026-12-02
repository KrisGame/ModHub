---
name: modhub-architecture
description: >-
  Navigate ModHub's Go backend container, Wails desktop bridge, Chi HTTP API,
  SQLite storage, and React frontend without redundant codebase scanning.
---

# ModHub Architecture Skill

## When to Use
Use when orienting on ModHub architecture, adding new features spanning backend and frontend, or reviewing module boundaries.

## Key Reference
Read the [architecture map](../../memory/architecture-map.md) and run `node scripts/dev/project-map.mjs --compact` if structure changed.

## Core Invariants
1. [container.go](../../../backend/internal/app/container.go) owns the domain managers.
2. Keep user-facing capabilities aligned across [router.go](../../../backend/internal/httpapi/router.go), [bridge.go](../../../backend/internal/desktop/bridge.go), and [bridge.ts](../../../frontend/src/services/bridge.ts) when desktop Wails bindings exist.
3. **Events**: Backend real-time state updates publish through `events.Bus` and subscribe in frontend via `subscribeBackendEvents`.
4. **Data Directory**: Runtime user data (`data/`) is strictly separated from source code and excluded from context packs.
