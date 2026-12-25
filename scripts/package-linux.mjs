import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  copyFileSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";

function git(...args) {
  return execFileSync("git", args, { encoding: "utf8" }).trim();
}
function digest(file) {
  return createHash("sha256").update(readFileSync(file)).digest("hex");
}
const revision = git("rev-parse", "HEAD");
if (git("status", "--porcelain")) throw new Error("Package a clean checkout.");
const build = revision.slice(0, 12);
const version = readFileSync("internal/catalog/tasks.go", "utf8").match(
  /const Version = "([a-z0-9.-]+)"/,
)[1];
const name = "agentgate-" + version + "-" + build + "-linux-amd64";
mkdirSync("bin", { recursive: true });
const staging = mkdtempSync("bin/package-");
const archive = join("bin", name + ".tar.gz");
try {
  const directory = join(staging, name);
  mkdirSync(directory);
  const files = [
    "deploy/install-linux.sh",
    "deploy/install-code-server.sh",
    "deploy/editor.socket",
    "deploy/editor@.service",
    "deploy/install-workbench.sh",
    "deploy/deepseek-worker.sh",
    "docs/linux.md",
    "SECURITY.md",
    ...readdirSync("deploy/systemd").map((file) => "deploy/systemd/" + file),
  ];
  for (const file of files) {
    const target = join(directory, file.split("/").at(-1));
    if (file.startsWith("deploy/")) {
      writeFileSync(
        target,
        readFileSync(file, "utf8").replaceAll("\r\n", "\n"),
      );
    } else {
      copyFileSync(file, target);
    }
  }
  execFileSync(
    "go",
    [
      "build",
      "-trimpath",
      "-buildvcs=false",
      "-ldflags",
      "-X github.com/VeryComplexAndLongName/AgentGate/internal/catalog.Build=" +
        build,
      "-o",
      join(directory, "agentgate"),
      "./cmd/agentgate",
    ],
    {
      env: { ...process.env, GOOS: "linux", GOARCH: "amd64", CGO_ENABLED: "0" },
      stdio: "inherit",
    },
  );
  writeFileSync(
    join(directory, "manifest.json"),
    JSON.stringify(
      {
        version,
        build,
        revision,
        platform: "linux",
        arch: "amd64",
        dependencies: ["systemd", "Git", "bubblewrap", "Codex CLI"],
        optional: [
          "Node.js and DeepSeek Harness",
          "OpenSpec and OpenSpec Workbench",
          "code-server (download on target)",
        ],
      },
      null,
      2,
    ) + "\n",
  );
  const checks = readdirSync(directory).map(
    (file) => digest(join(directory, file)) + "  " + file,
  );
  writeFileSync(join(directory, "SHA256SUMS"), checks.join("\n") + "\n");
  execFileSync("tar", ["-czf", archive, "-C", staging, name], {
    stdio: "inherit",
  });
  writeFileSync(
    archive + ".sha256",
    digest(archive) + "  " + name + ".tar.gz\n",
  );
  console.log(archive);
} finally {
  rmSync(staging, { recursive: true, force: true });
}
