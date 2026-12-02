import fs from "node:fs";
import path from "node:path";
import { ROOT_DIR, getLatestCheckpoint, hasGit, isContextFile, runCmd, sha256File, walkFiles } from "./_lib.mjs";

const rawArgs = process.argv.slice(2);
const runAll = rawArgs.includes("--all");
const runBuild = rawArgs.includes("--build");
const quiet = rawArgs.includes("--quiet");
const fileArgs = rawArgs.filter((a) => !a.startsWith("--"));

function detectChangedFiles() {
  if (fileArgs.length > 0) return fileArgs.map((f) => f.replaceAll("\\", "/"));

  if (hasGit(ROOT_DIR)) {
    const res = runCmd("git", ["status", "--porcelain=v1", "-z", "--untracked-files=all"], ROOT_DIR);
    if (res.status === 0) {
      const entries = res.stdout.split("\0").filter(Boolean);
      const files = [];
      for (let index = 0; index < entries.length; index++) {
        const entry = entries[index];
        files.push(entry.slice(3));
        if (/[RC]/.test(entry.slice(0, 2))) files.push(entries[++index]);
      }
      return files.filter(Boolean);
    }
  }

  const latest = getLatestCheckpoint();
  if (latest && latest.files) {
    const current = walkFiles(ROOT_DIR, { skipBinary: true });
    const changed = [];
    for (const f of current) {
      const prev = latest.files[f.relPath];
      if (!prev || prev.size !== f.size || prev.sha256 !== sha256File(f.fullPath)) {
        changed.push(f.relPath);
      }
    }
    return changed;
  }
  return [];
}

function frontmatter(file) {
  const content = fs.readFileSync(file, "utf8");
  return content.match(/^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/)?.[1] || "";
}

function validateAgentsToolkit() {
  let ok = true;
  const fail = (message) => {
    console.error(`[FAIL] ${message}`);
    ok = false;
  };
  const skillsDir = path.join(ROOT_DIR, ".agents", "skills");
  if (fs.existsSync(skillsDir)) {
    for (const entry of fs.readdirSync(skillsDir)) {
      const skillFile = path.join(skillsDir, entry, "SKILL.md");
      if (!fs.existsSync(skillFile)) continue;
      const meta = frontmatter(skillFile);
      const name = meta.match(/^name:[ \t]*(\S+)[ \t]*$/m)?.[1];
      if (name !== entry || !/^description:[ \t]*\S+/m.test(meta)) {
        fail(`Invalid SKILL.md frontmatter: ${skillFile}`);
      }
    }
  }
  const manifestPath = ".agents/memory/context-manifest.json";
  try {
    const manifest = JSON.parse(fs.readFileSync(path.join(ROOT_DIR, manifestPath), "utf8"));
    if (!manifest.domains || typeof manifest.domains !== "object" || Array.isArray(manifest.domains)) {
      fail(`Invalid domains in ${manifestPath}`);
    }
    for (const [section, files] of Object.entries({
      ...manifest.domains, alwaysReadMemory: manifest.alwaysReadMemory,
    })) {
      if (!Array.isArray(files) || files.length === 0) {
        fail(`Expected a non-empty path list in ${manifestPath} (${section})`);
        continue;
      }
      for (const file of files) {
        if (typeof file !== "string" || !isContextFile(file) ||
            !fs.statSync(path.join(ROOT_DIR, file), { throwIfNoEntry: false })?.isFile()) {
          fail(`Missing or excluded context path in ${section}: ${JSON.stringify(file)}`);
        }
      }
    }
  } catch (error) {
    fail(`Cannot validate ${manifestPath}: ${error.message}`);
  }

  const configPath = ".codex/config.toml";
  const configFile = path.join(ROOT_DIR, configPath);
  const config = fs.existsSync(configFile) ? fs.readFileSync(configFile, "utf8") : "";
  const agentSettings = config.match(/^\[agents\][ \t]*\r?\n([^\[]*)/m)?.[1] || "";
  if (!/^max_concurrent_threads_per_session[ \t]*=[ \t]*[1-9]\d*[ \t]*$/m.test(agentSettings)) {
    fail(`Missing positive agent concurrency setting in ${configPath}`);
  }
  const roleDir = ".codex/agents";
  const requiredRoles = ["architect", "developer", "qa-engineer", "reviewer"];
  for (const role of requiredRoles) {
    const rel = `${roleDir}/${role}.toml`;
    const file = path.join(ROOT_DIR, rel);
    if (!fs.existsSync(file)) {
      fail(`Missing Codex role: ${rel}`);
      continue;
    }
    const body = fs.readFileSync(file, "utf8");
    const name = body.match(/^name[ \t]*=[ \t]*"([^"]+)"[ \t]*$/m)?.[1];
    if (name !== role || !/^description[ \t]*=[ \t]*"[^"\r\n]+"/m.test(body) ||
        !/^developer_instructions[ \t]*=[ \t]*"""[ \t]*\r?\n\s*\S[\s\S]*?^"""[ \t]*$/m.test(body)) {
      fail(`Invalid Codex role fields: ${rel}`);
    }
  }
  if (!fs.existsSync(path.join(skillsDir, "modhub-task", "SKILL.md"))) {
    fail("Missing Codex workflow skill: modhub-task");
  }

  const scriptsDir = path.join(ROOT_DIR, "scripts", "dev");
  if (fs.existsSync(scriptsDir)) {
    for (const f of fs.readdirSync(scriptsDir).filter((x) => x.endsWith(".mjs"))) {
      const res = runCmd("node", ["--check", path.join(scriptsDir, f)], ROOT_DIR);
      if (res.status !== 0) {
        fail(`Syntax error in scripts/dev/${f}: ${res.stderr || res.error?.message}`);
      }
    }
  }
  if (ok) console.log("[PASS] Toolkit validation (.agents, .codex and scripts/dev)");
  return ok;
}

function reportResult(res, label) {
  const passed = res.status === 0;
  if (!quiet || !passed) {
    if (res.error) console.error(res.error.message);
    if (res.stdout) process.stdout.write(res.stdout);
    if (res.stderr) process.stderr.write(res.stderr);
  }
  console.log(`[${passed ? "PASS" : "FAIL"}] ${label}`);
  return passed;
}

const changed = detectChangedFiles();
console.log(`Smart Check Scope (${runAll ? "ALL" : changed.length ? `${changed.length} changed file(s)` : "toolkit + baseline"}):`);
if (changed.length > 0 && changed.length <= 20) {
  for (const f of changed) console.log(`  - ${f}`);
}

const goPkgs = new Set();
let needFrontend = runAll || runBuild;
let needToolkit = runAll || changed.length === 0;

for (const f of changed) {
  if (f.startsWith("backend/internal/")) {
    const parts = f.split("/");
    if (parts[2]) goPkgs.add(`./internal/${parts[2]}`);
  } else if (f.startsWith("backend/")) {
    goPkgs.add("./...");
  } else if (f.startsWith("frontend/")) {
    needFrontend = true;
  } else if (f.startsWith(".agents/") || f.startsWith(".codex/") || f.startsWith("scripts/dev/") || f.startsWith(".github/workflows/") || /^(build|dev|start)\.(bat|sh)$/.test(f) || f.endsWith("AGENTS.md")) {
    needToolkit = true;
  }
}

let allPassed = true;

if (needToolkit) {
  if (!validateAgentsToolkit()) allPassed = false;
  const res = runCmd(process.execPath, ["--test", "scripts/dev/toolkit.test.mjs"], ROOT_DIR);
  if (!reportResult(res, "Toolkit regression tests")) allPassed = false;
}

// Go embeds webdist at compile time. Build it first on a clean checkout.
if ((runAll || goPkgs.size > 0) && !fs.existsSync(path.join(ROOT_DIR, "backend", "webdist", "index.html"))) {
  const npmCmd = process.platform === "win32" ? "npm.cmd" : "npm";
  console.log("Preparing embedded frontend for Go checks...");
  const res = runCmd(npmCmd, ["run", "build"], path.join(ROOT_DIR, "frontend"));
  if (!reportResult(res, "Embedded frontend build")) process.exit(1);
  if (runAll || runBuild) needFrontend = false;
}

if (runAll || goPkgs.size > 0) {
  const targetPkgs = runAll ? ["./..."] : [...goPkgs];
  console.log(`Running Go tests: go test ${targetPkgs.join(" ")}`);
  const res = runCmd("go", ["test", ...targetPkgs], path.join(ROOT_DIR, "backend"));
  if (!reportResult(res, "Go tests")) allPassed = false;
} else {
  console.log("[SKIP] Go tests (no backend changes detected; pass --all to force)");
}

if (needFrontend) {
  const npmCmd = process.platform === "win32" ? "npm.cmd" : "npm";
  const npxCmd = process.platform === "win32" ? "npx.cmd" : "npx";
  if (runBuild || runAll) {
    console.log("Running frontend build (tsc --noEmit && vite build)...");
    const res = runCmd(npmCmd, ["run", "build"], path.join(ROOT_DIR, "frontend"));
    if (!reportResult(res, "Frontend build")) allPassed = false;
  } else {
    console.log("Running frontend typecheck (npx tsc --noEmit)...");
    const res = runCmd(npxCmd, ["tsc", "--noEmit"], path.join(ROOT_DIR, "frontend"));
    if (!reportResult(res, "Frontend typecheck")) allPassed = false;
  }
} else {
  console.log("[SKIP] Frontend check (no frontend changes detected; pass --all to force)");
}

process.exit(allPassed ? 0 : 1);
