// Runs in a private namespace with a disposable project and no host network.
import { execFileSync, spawn } from "node:child_process";
import { randomUUID } from "node:crypto";
import { createInterface } from "node:readline";
import { once } from "node:events";

const [stage, change, agent, note] = process.argv.slice(1);
const git = (...args) => execFileSync("git", args, { stdio: "ignore" });
const cli = "/opt/agentgate/workbench/node_modules/.bin/";
git("init", "--quiet", "--template=", "-b", "workbench");
git("config", "user.name", process.env.GIT_AUTHOR_NAME);
git("config", "user.email", process.env.GIT_AUTHOR_EMAIL);
git("add", "-f", "--", ".");
git("commit", "--quiet", "--no-gpg-sign", "-m", "Stage input");
if (stage === "archive") {
  execFileSync(
    cli + "openspec",
    ["validate", change, "--type", "change", "--strict"],
    { stdio: "inherit" },
  );
  execFileSync(cli + "openspec", ["archive", change, "--yes"], {
    stdio: "inherit",
  });
  execFileSync(cli + "openspec", ["validate", "--specs", "--strict"], {
    stdio: "inherit",
  });
} else {
  const child = spawn(
    cli + "openspec-ui-cli",
    [
      "open",
      "workbench",
      "--cwd",
      "/project",
      "--port",
      "0",
      "--format",
      "json",
    ],
    { stdio: ["ignore", "pipe", "ignore"] },
  );
  const lines = createInterface({ input: child.stdout });
  let ws;
  try {
    const [line] = await once(lines, "line");
    const { url } = JSON.parse(line);
    const target = new URL(url);
    if (target.hostname !== "127.0.0.1" || target.protocol !== "http:")
      throw Error("Unexpected Workbench address");
    const token = new URLSearchParams(target.hash.slice(1)).get("token");
    ws = new WebSocket("ws://" + target.host + "/api/ws", [
      "openspec-ui",
      "openspec-ui-token." + token,
    ]);
    const runId = randomUUID();
    await new Promise((resolve, reject) => {
      ws.onopen = () =>
        ws.send(
          JSON.stringify({
            runId,
            cwd: "/project",
            agentId: agent + "-cli-acp",
            kind:
              { propose: "plan", apply: "implement", plan: "update" }[stage] ||
              stage,
            context: {
              changeDir: "/project/openspec/changes/" + change,
              notes: note,
              promptContext: note,
            },
          }),
        );
      ws.onerror = ws.onclose = () => reject(Error("Workbench disconnected"));
      ws.onmessage = ({ data }) => {
        const event = JSON.parse(data);
        if (event.runId !== runId) return;
        if (event.kind === "completed") resolve();
        if (event.kind === "failed" || event.kind === "cancelled")
          reject(Error(event.reason || "Stage interrupted"));
      };
    });
  } finally {
    ws?.close();
    lines.close();
    child.kill("SIGTERM");
  }
}
