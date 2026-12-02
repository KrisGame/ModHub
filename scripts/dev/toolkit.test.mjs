import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { ROOT_DIR, isContextFile } from "./_lib.mjs";

function run(script, ...args) {
  const result = spawnSync(process.execPath, [`scripts/dev/${script}.mjs`, ...args], {
    cwd: ROOT_DIR,
    encoding: "utf8",
  });
  assert.ifError(result.error);
  return result;
}

test("modpacks context points to both current dialogs", () => {
  const result = run("context-pack", "--task", "modpacks");
  assert.equal(result.status, 0, result.stderr);
  assert.doesNotMatch(result.stdout, /\[MISSING\]/);
  assert.match(result.stdout, /ImportModpackModal\.tsx/);
  assert.match(result.stdout, /ExportModpackModal\.tsx/);
});

test("symbol lookup finds the exact declaration and a related test", () => {
  const result = run("context-pack", "--task", "launcher", "--symbol", "BuildLaunchSpec");
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /launcher\/args\.go:\d+\s+func BuildLaunchSpec\(/);
  assert.match(result.stdout, /launcher\/launcher_test\.go:\d+\s+Test/);
  assert.doesNotMatch(result.stdout, /Memory pointers|func NewManager/);
  const missing = run("context-pack", "--task", "launcher", "--symbol", "LaunchSpec");
  assert.doesNotMatch(missing.stdout, /func BuildLaunchSpec\(/);
});

test("context output fits the byte budget including the truncation notice", () => {
  for (const limit of ["256", "700"]) {
    const result = run("context-pack", "--task", "modpacks", "--with-snippets", "--max-bytes", limit);
    assert.equal(result.status, 0, result.stderr);
    assert.ok(Buffer.byteLength(result.stdout) <= Number(limit));
    assert.match(result.stdout, /truncated/);
  }
  assert.equal(run("context-pack", "--task", "modpacks", "--max-bytes").status, 1);
});

test("context paths exclude runtime, generated, secret and external files", () => {
  assert.equal(isContextFile("frontend/src/App.tsx"), true);
  for (const file of ["data/config.json", "backend/webdist/index.html", "modhub.exe", ".env.dev", "../outside.go", "C:/outside.go", "backend\\config.json"]) {
    assert.equal(isContextFile(file), false, file);
  }
});

test("release version check accepts the workspace version and rejects a different release", () => {
  const result = run("release-preflight", "--version-only");
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /\[PASS\] Release version/);
  const mismatch = run("release-preflight", "--version-only", "--version", "invalid");
  assert.equal(mismatch.status, 1);
  assert.match(mismatch.stderr, /desktop reports/);
});
