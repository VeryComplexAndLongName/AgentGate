import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";

const file = "release-history.json";
const repository = "VeryComplexAndLongName/AgentGate";
const prefix = "https://github.com/" + repository + "/commit/";
const version = readFileSync("internal/catalog/tasks.go", "utf8").match(
  /^const Version = "([^"]+)"$/m,
)?.[1];
const api = readFileSync("api/openapi.yaml", "utf8").match(
  /^  version: (\S+)$/m,
)?.[1];
const history = JSON.parse(readFileSync(file, "utf8"));

function requireThat(condition, message) {
  if (!condition) throw new Error(message);
}

requireThat(version && api === version, "Server and API versions must agree.");
requireThat(
  history.schema_version === 1 && history.repository === repository &&
    Array.isArray(history.products) && history.products.length,
  "Invalid release history.",
);

const recording = process.argv[2] === "--record";
if (recording) {
  const summary = process.argv.slice(3).join(" ").trim();
  requireThat(summary, "Supply the release summary.");
  requireThat(
    !history.products.some((entry) => entry.version === version),
    "This version is already recorded.",
  );
  const git = (...args) => execFileSync("git", args, { encoding: "utf8" }).trim();
  requireThat(!git("status", "--porcelain"), "Commit the version change first.");
  history.products.unshift({
    id: "agentgate",
    name: "AgentGate Workbench",
    version,
    prerelease: version.endsWith("-preview"),
    released_at: new Date(git("show", "-s", "--format=%cI", "HEAD")).toISOString(),
    summary,
    links: { release: prefix + git("rev-parse", "HEAD") },
  });
}

const versions = new Set();
let newest = Infinity;
for (const entry of history.products) {
  const date = Date.parse(entry.released_at);
  requireThat(
    entry.id === "agentgate" && entry.name === "AgentGate Workbench" &&
      /^\d+\.\d+\.\d+(-preview)?$/.test(entry.version) &&
      entry.prerelease === entry.version.endsWith("-preview") &&
      !versions.has(entry.version) && date < newest &&
      typeof entry.summary === "string" && entry.summary.trim() &&
      entry.links?.release?.startsWith(prefix) &&
      /^[a-f0-9]{40}$/.test(entry.links.release.slice(prefix.length)),
    "Invalid or duplicate release: " + entry.version,
  );
  newest = date;
  versions.add(entry.version);
}
requireThat(
  history.products[0].version === version,
  "Record the new version with npm run release:note before publishing.",
);
if (recording) writeFileSync(file, JSON.stringify(history, null, 2) + "\n");
