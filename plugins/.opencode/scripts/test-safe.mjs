// Keep every plugin test invocation, including focused runs, in a memory-limited scope.
import { existsSync, readdirSync } from "node:fs";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { fileURLToPath } from "node:url";
import { basename, isAbsolute, relative, resolve } from "node:path";

const repoRoot = fileURLToPath(new URL("../../../", import.meta.url));
const pluginsRoot = resolve(repoRoot, "plugins/.opencode/plugins");
// npm test --prefix sets the cwd to the plugin package directory.
const pluginRoot = resolve(process.cwd());
const pluginName = basename(pluginRoot);
const pluginRelative = relative(pluginsRoot, pluginRoot).replaceAll("\\", "/");
if (
  !pluginRelative ||
  pluginRelative.startsWith("..") ||
  isAbsolute(pluginRelative) ||
  pluginRelative.includes("/") ||
  !existsSync(resolve(pluginRoot, "package.json"))
) {
  console.error(
    "Run plugin tests from a plugin package with npm test --prefix plugins/.opencode/plugins/<plugin> -- <test file>",
  );
  process.exit(2);
}
const allFiles = readdirSync(pluginRoot)
  .filter((name) => name.endsWith(".test.js"))
  .sort();

const args = process.argv.slice(2);
const mode = args.shift();
if (mode !== "default") {
  console.error(
    `Usage: npm test --prefix plugins/.opencode/plugins/${pluginName} -- [file.test.js ...] [--name=regex]`,
  );
  process.exit(2);
}
let namePattern;
const requested = [];
for (const arg of args) {
  if (
    arg.startsWith("--name=") &&
    arg.length > 7 &&
    namePattern === undefined
  ) {
    namePattern = arg.slice(7);
    try {
      new RegExp(namePattern);
    } catch {
      console.error("Invalid --name regular expression");
      process.exit(2);
    }
  } else if (!arg.startsWith("-") && arg) {
    requested.push(arg);
  } else {
    console.error(`Unknown or invalid test argument: ${arg}`);
    process.exit(2);
  }
}

function reportUnknown(file) {
  console.error(
    `Unknown test file or file outside plugin ${pluginName}: ${file}`,
  );
  console.error(
    allFiles.length
      ? `Available tests in ${pluginName}: ${allFiles.join(", ")}`
      : `No *.test.js files found in ${pluginRoot}`,
  );
  process.exit(2);
}

const files = requested.length
  ? requested.map((file) => {
      const normalized = file.replaceAll("\\", "/");
      const candidates = isAbsolute(normalized)
        ? [resolve(normalized)]
        : [
            resolve(pluginRoot, normalized.replace(/^\.\//, "")),
            resolve(repoRoot, normalized.replace(/^\.\//, "")),
          ];
      for (const candidate of candidates) {
        const rel = relative(pluginRoot, candidate).replaceAll("\\", "/");
        if (allFiles.includes(rel)) return rel;
      }
      reportUnknown(file);
    })
  : allFiles;
if (!files.length) {
  console.error("No test files selected");
  process.exit(2);
}
if (process.platform !== "linux") {
  console.error(
    "Safe test execution requires Linux systemd user scopes; no tests were started.",
  );
  process.exit(1);
}

let active;
let interrupted = false;
function stop(signal) {
  if (!active || active.exitCode !== null || active.signalCode !== null) return;
  try {
    process.kill(-active.pid, signal);
  } catch {
    active.kill(signal);
  }
}
for (const signal of ["SIGINT", "SIGTERM"]) {
  process.on(signal, () => {
    interrupted = true;
    stop(signal);
  });
}

async function run(file) {
  const label = file;
  console.log(`\nRunning ${label} (1 GiB limit, no swap)`);
  const nodeArgs = ["--test", "--test-concurrency=1"];
  if (namePattern !== undefined) {
    nodeArgs.push(`--test-name-pattern=${namePattern}`);
  }
  nodeArgs.push(file);
  const child = spawn(
    "systemd-run",
    [
      "--user",
      "--scope",
      "--quiet",
      "-p",
      "MemoryMax=1G",
      "-p",
      "MemorySwapMax=0",
      "--",
      process.execPath,
      ...nodeArgs,
    ],
    {
      cwd: pluginRoot,
      env: {
        ...process.env,
        NODE_OPTIONS: [process.env.NODE_OPTIONS, "--max-old-space-size=512"]
          .filter(Boolean)
          .join(" "),
      },
      stdio: "inherit",
      detached: true,
    },
  );
  active = child;
  let timedOut = false;
  let forceStop;
  const timeout = setTimeout(() => {
    timedOut = true;
    console.error(`${label} exceeded 15 minutes; stopping it`);
    stop("SIGTERM");
    forceStop = setTimeout(() => stop("SIGKILL"), 5000);
    forceStop.unref();
  }, 15 * 60_000);
  try {
    const [code, signal] = await once(child, "close");
    if (signal) console.error(`${label} stopped by ${signal}`);
    if (code !== 0 || signal || timedOut)
      console.error(`FAILED: ${label} (exit ${code ?? "none"})`);
    return code === 0 && !signal && !timedOut;
  } catch (error) {
    console.error(
      `Could not start memory-limited test ${label}: ${error.message}. No uncapped fallback.`,
    );
    interrupted = true;
    return false;
  } finally {
    clearTimeout(timeout);
    clearTimeout(forceStop);
    active = undefined;
  }
}

let failed = false;
for (const file of [...new Set(files)]) {
  if (interrupted) break;
  if (!(await run(file))) {
    failed = true;
    console.error("Stopping after failure; remaining test files were not run.");
    break;
  }
}
process.exitCode = failed || interrupted ? 1 : 0;
