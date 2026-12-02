---
name: debugging-testing
description: >-
  Investigate bugs systematically with root-cause tracing, minimal repros, and
  targeted Go and TypeScript verification before full builds.
---

# Debugging & Testing Discipline

## When to Use
Use when diagnosing runtime crashes, OAuth errors, mod install bugs, download failures, or UI regressions.

## Workflow
1. **Scope First**: Run `node scripts/dev/context-pack.mjs --task <domain>` to locate exact files instead of guessing.
2. **Reproduce**: Trace backend -> transport (`bridge.ts` / `router.go`) -> frontend state (`hooks/`) before changing code.
3. **Add Regression Tests**: Write focused Go `*_test.go` cases (table-driven, temporary dirs via `t.TempDir()`, no side effects on `d:\modhub\data`).
4. **Targeted Check**: Run `node scripts/dev/smart-check.mjs --quiet <changed-files>`. Follow the project verification rules for the final full pass.
5. **Cleanup**: Never leave temporary logs or `.tmp` artifacts behind (`node scripts/dev/cleanup.mjs`).

## Launcher triage

1. Capture the Minecraft version, loader and version, Java major and architecture, profile state, launch phase, and exit code. Use a short excerpt around the first actionable error or deepest relevant cause. Remove credentials, account names, and personal paths before sharing it.
2. Match the failure phase to the entry point. Use `--task launcher --symbol BuildLaunchSpec` for preflight/JVM arguments, `--task launcher --symbol AnalyzeCrash` for game exits, and `--task runtime` for Java discovery. For a loader or dependency error, inspect the affected profile and the `instances` or `mods` context.
3. Give the likely cause with evidence, the code location, and the smallest verification command. Start with `go test ./internal/launcher -run <test>` from `backend`, or target `./internal/runtime` for Java discovery.
