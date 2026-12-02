import { execFileSync, spawn } from "node:child_process";
import fs from "node:fs";
import net from "node:net";
import os from "node:os";
import path from "node:path";
import { setTimeout as delay } from "node:timers/promises";
import { parseArgs } from "node:util";
import { ROOT_DIR } from "./_lib.mjs";

const backend = path.join(ROOT_DIR, "backend");

function checkVersion(expected) {
  const read = (file) => fs.readFileSync(path.join(backend, file), "utf8");
  const app = read("internal/desktop/bridge.go").match(/^const AppVersion = "(\d+\.\d+\.\d+)"$/m)?.[1];
  if (!app) throw new Error("Cannot read the desktop AppVersion.");
  if (expected !== undefined && expected !== app) throw new Error(`Expected ${expected}; desktop reports ${app}.`);
  const wails = JSON.parse(read("wails.json"));
  const windows = JSON.parse(read("build/windows/info.json"));
  const manifest = read("build/windows/wails.exe.manifest").match(/<assemblyIdentity\b[^>]*\bversion="([^"]+)"/)?.[1];
  const fields = [
    ["Wails productVersion", wails.info?.productVersion, app],
    ["Windows ProductVersion", windows.info?.["0000"]?.ProductVersion, app],
    ["Windows file_version", windows.fixed?.file_version, app + ".0"],
    ["Windows manifest version", manifest, app + ".0"],
  ];
  const mismatches = fields.filter(([, actual, wanted]) => actual !== wanted);
  if (mismatches.length) {
    throw new Error(mismatches.map(([field, actual, wanted]) => `${field}: ${actual}; expected ${wanted}`).join("\n"));
  }
  console.log(`[PASS] Release version ${app}`);
}

async function localPort() {
  const server = net.createServer();
  await new Promise((resolve, reject) => {
    server.once("error", reject);
    server.listen(0, "127.0.0.1", resolve);
  });
  const { port } = server.address();
  await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
  return port;
}

async function smokeWeb(exe, cwd) {
  const port = await localPort();
  const origin = `http://127.0.0.1:${port}`;
  const child = spawn(exe, ["--web"], {
    cwd,
    env: { ...process.env, MODHUB_DATA_DIR: path.join(cwd, "data"), PORT: String(port), NO_TRAY: "1", NO_BROWSER: "1" },
    stdio: ["ignore", "ignore", "pipe"],
    windowsHide: true,
  });
  let closed = false;
  let startup = "";
  let startError;
  const stopped = new Promise((resolve) => child.once("close", () => {
    closed = true;
    resolve();
  }));
  child.once("error", (error) => { startError = error; });
  child.stderr.setEncoding("utf8").on("data", (chunk) => {
    startup = (startup + chunk).slice(-4096);
  });

  try {
    const ready = `Web mode listening on ${origin}`;
    const deadline = Date.now() + 20000;
    while (!startup.includes(ready) && !closed && !startError && Date.now() < deadline) await delay(100);
    if (startError) throw startError;
    if (closed || !startup.includes(ready)) throw new Error("The release executable did not start in web mode.");

    const get = (url) => fetch(url, { signal: AbortSignal.timeout(3000), redirect: "error" });
    const health = await get(origin + "/api/health");
    const state = await health.json();
    if (!health.ok || state.ok !== true || !(state.schema_version > 0)) throw new Error("Health check failed.");
    const page = await get(origin + "/");
    const html = await page.text();
    const entry = html.match(/<script\b[^>]*\bsrc="(\/assets\/[^"]+\.js)"/)?.[1];
    if (!page.ok || !entry) throw new Error("Embedded frontend entry was not served.");
    const asset = await get(origin + entry);
    if (!asset.ok || !asset.headers.get("content-type")?.includes("javascript")) {
      throw new Error("Embedded JavaScript bundle was not served.");
    }
    await asset.body?.cancel();
    console.log("[PASS] Packaged executable web smoke (health, SQLite schema, embedded frontend)");
  } finally {
    if (!closed) child.kill();
    await stopped;
  }
}

async function run() {
  const { values } = parseArgs({
    options: { version: { type: "string" }, "version-only": { type: "boolean" } },
  });
  checkVersion(values.version);
  if (values["version-only"]) return;
  if (process.platform !== "win32") throw new Error("Run the executable smoke on Windows, or pass --version-only.");

  execFileSync(process.execPath, ["scripts/dev/smart-check.mjs", "--all", "--quiet"], { cwd: ROOT_DIR, stdio: "inherit" });
  execFileSync("go", ["vet", "./..."], { cwd: backend, stdio: "inherit" });
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), "modhub-preflight-"));
  try {
    const exe = path.join(temp, "modhub-preflight.exe");
    execFileSync("go", ["build", "-tags", "desktop,production", "-ldflags=-s -w -H=windowsgui", "-o", exe, "."], {
      cwd: backend,
      env: { ...process.env, CGO_ENABLED: "0" },
      stdio: "inherit",
    });
    execFileSync("powershell.exe", [
      "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", path.join(ROOT_DIR, "scripts", "dev", "set-exe-icon.ps1"),
      "-Executable", exe, "-Icon", path.join(backend, "build", "windows", "icon.ico"),
    ], { cwd: ROOT_DIR, stdio: "inherit" });
    console.log("[PASS] Windows executable build");
    await smokeWeb(exe, temp);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true, maxRetries: 3 });
  }
}

try {
  await run();
} catch (error) {
  console.error(`[FAIL] Release preflight: ${error.message}`);
  process.exitCode = 1;
}
