import fs from "node:fs";
import path from "node:path";
import { ROOT_DIR, estimateTokens, formatBytes, isContextFile, walkFiles } from "./_lib.mjs";

const argv = process.argv.slice(2);
const listOnly = argv.includes("--list");
const withSnippets = argv.includes("--with-snippets");

function getArgValue(flag, fallback) {
  const idx = argv.indexOf(flag);
  if (idx !== -1 && idx + 1 < argv.length) return argv[idx + 1];
  return fallback;
}

const taskQuery = getArgValue("--task", "").trim().toLowerCase();
const symbol = getArgValue("--symbol", "").trim();
const maxBytes = Number(getArgValue("--max-bytes", argv.includes("--max-bytes") ? "" : "10000"));

if (!Number.isSafeInteger(maxBytes) || maxBytes < 256 ||
    (argv.includes("--symbol") && !/^[A-Za-z_$][\w$]*$/.test(symbol))) {
  console.error("Expected --max-bytes of at least 256 and a single identifier for --symbol.");
  process.exit(1);
}

const manifestPath = path.join(ROOT_DIR, ".agents", "memory", "context-manifest.json");
if (!fs.existsSync(manifestPath)) {
  console.error("Missing .agents/memory/context-manifest.json");
  process.exit(1);
}

const manifest = JSON.parse(fs.readFileSync(manifestPath, "utf8"));
const domains = manifest.domains || {};

if (listOnly || !taskQuery) {
  console.log("Available context domains:");
  for (const [k, files] of Object.entries(domains)) {
    console.log(`  --task ${k.padEnd(14)} (${files.length} curated files)`);
  }
  console.log("Example: node scripts/dev/context-pack.mjs --task launcher --symbol BuildLaunchSpec");
  process.exit(listOnly ? 0 : 1);
}

let matchedFiles = [];
const matchedDomains = [];
for (const [domain, files] of Object.entries(domains)) {
  if (domain === taskQuery || domain.includes(taskQuery) || taskQuery.includes(domain)) {
    matchedDomains.push(domain);
    matchedFiles.push(...files);
  }
}

if (matchedFiles.length === 0) {
  const allFiles = walkFiles(ROOT_DIR, { skipBinary: true });
  matchedFiles = allFiles
    .filter((f) => f.relPath.toLowerCase().includes(taskQuery))
    .slice(0, 12)
    .map((f) => f.relPath);
}

matchedFiles = [...new Set(matchedFiles)].filter(isContextFile);

function readLines(relPath) {
  const fullPath = path.join(ROOT_DIR, relPath);
  if (!fs.statSync(fullPath, { throwIfNoEntry: false })?.isFile()) return null;
  if (!isContextFile(path.relative(ROOT_DIR, fs.realpathSync(fullPath)).split(path.sep).join("/"))) return null;
  const text = fs.readFileSync(fullPath, "utf8");
  return { lines: text.split(/\r?\n/), bytes: Buffer.byteLength(text, "utf8") };
}

function extractOutline(relPath) {
  const source = readLines(relPath);
  if (!source) return null;
  const { lines, bytes } = source;
  const symbols = [];
  const ext = path.extname(relPath);
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    if (ext === ".go" && /^(func|type)\s+/.test(line)) {
      symbols.push(`L${i + 1}: ${line.replace(/\{.*$/, "").trim()}`);
    } else if ((ext === ".ts" || ext === ".tsx") && /^export\s+(async\s+)?(function|const|type|interface|class)\s+/.test(line)) {
      symbols.push(`L${i + 1}: ${line.replace(/\{.*$/, "").trim()}`);
    }
    if (symbols.length >= 16) break;
  }
  return {
    lines: lines.length,
    bytes,
    symbols,
    head: withSnippets ? lines.slice(0, 28).join("\n") : "",
  };
}

function declarationName(relPath, line) {
  if (relPath.endsWith(".go")) {
    return line.match(/^(?:func\s+(?:\([^)]*\)\s*)?|type\s+)(\w+)/)?.[1];
  }
  return line.match(/^(?:export\s+(?:default\s+)?)?(?:declare\s+)?(?:async\s+)?(?:function\*?|const|let|type|interface|class|enum)\s+([\w$]+)/)?.[1];
}

function symbolLocations() {
  const declarations = [];
  const tests = new Set();
  const directories = new Set();
  for (const rel of matchedFiles.filter((file) => /\.(go|tsx?)$/.test(file))) {
    const source = readLines(rel);
    if (!source) continue;
    for (const [index, line] of source.lines.entries()) {
      if (declarationName(rel, line) !== symbol) continue;
      declarations.push(`${rel}:${index + 1}  ${line.trim()}`);
      directories.add(path.posix.dirname(rel));
    }
  }
  for (const dir of directories) {
    for (const file of fs.readdirSync(path.join(ROOT_DIR, dir)).sort()) {
      if (!/(_test\.go|\.(test|spec)\.tsx?)$/.test(file)) continue;
      const rel = path.posix.join(dir, file);
      if (!isContextFile(rel)) continue;
      const source = readLines(rel);
      if (!source) continue;
      let test;
      for (const [index, line] of source.lines.entries()) {
        const goFunction = rel.endsWith(".go") && line.match(/^func (\w+)\(/)?.[1];
        const goTest = goFunction && goFunction.startsWith("Test") ? goFunction : undefined;
        const jsTest = !rel.endsWith(".go") && line.match(/^\s*(?:it|test)(?:\.\w+)?\(\s*["'`]([^"'`]+)["'`]/)?.[1];
        if (goFunction) test = undefined;
        if (goTest || jsTest) test = `${rel}:${index + 1}  ${goTest || jsTest}`;
        if ((line.match(/[A-Za-z_$][\w$]*/g) || []).includes(symbol)) {
          tests.add(test || `${rel}:${index + 1}  (symbol reference)`);
        }
      }
    }
  }
  const locations = declarations.length ? declarations : ["No declaration found in the selected files."];
  if (tests.size) locations.push("", "Related tests", ...tests);
  return locations;
}

function* outlines() {
  for (const rel of matchedFiles) {
    const info = extractOutline(rel);
    if (!info) {
      yield `[MISSING] ${rel}`;
      continue;
    }
    yield* [
      `FILE: ${rel} (${info.lines} lines, ${formatBytes(info.bytes)})`,
      ...(info.symbols.length ? info.symbols.map((line) => `  ${line}`) : ["  (no top-level Go/TS exports detected)"]),
      ...(info.head ? ["  --- head preview ---", ...info.head.split("\n").map((line) => `  ${line}`)] : []),
      "",
    ];
  }
}

function* contextLines() {
  yield `=== ModHub Context Pack: "${taskQuery}"${symbol ? ` / ${symbol}` : ""} ===`;
  if (matchedDomains.length) yield `Matched domains: ${matchedDomains.join(", ")}`;
  if (!symbol) yield `Memory pointers: ${(manifest.alwaysReadMemory || []).join(", ")}`;
  yield "";
  yield* symbol ? symbolLocations() : outlines();
}

const truncated = `...truncated at --max-bytes=${maxBytes}\n`;
const footer = `Estimated pack tokens: ~${estimateTokens(maxBytes)}\n`;
const budget = maxBytes - Buffer.byteLength(truncated + footer, "utf8");
let output = "";
let bytes = 0;
for (const line of contextLines()) {
  const lineBytes = Buffer.byteLength(line, "utf8") + 1;
  if (bytes + lineBytes > budget) {
    output += truncated;
    break;
  }
  output += line + "\n";
  bytes += lineBytes;
}
process.stdout.write(output + `Estimated pack tokens: ~${estimateTokens(Buffer.byteLength(output, "utf8"))}\n`);
