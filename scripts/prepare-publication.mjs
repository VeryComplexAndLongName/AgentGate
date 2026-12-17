// Run from the trusted checkout after inspecting the entire range being published.
import { execFileSync } from "node:child_process";

const target = "VeryComplexAndLongName/AgentGate";
const context = "Quality / Verify AgentGate (push)";
function git(...args) {
  return execFileSync("git", args, { encoding: "utf8" }).trim();
}
function requireThat(condition, message) {
  if (!condition) throw new Error(message);
}

const { GITEA_URL, GITEA_TOKEN } = process.env;
requireThat(GITEA_URL && GITEA_TOKEN, "Set GITEA_URL and GITEA_TOKEN.");
const source = new URL(git("remote", "get-url", "origin"));
requireThat(
  source.origin === new URL(GITEA_URL).origin &&
    /^\/HimPromProekt\/AgentGate(\.git)?$/.test(source.pathname),
  "Unexpected Gitea origin.",
);
requireThat(
  git("remote", "get-url", "--push", "github") ===
    "https://github.com/" + target + ".git",
  "Unexpected GitHub remote.",
);

git("fetch", "origin", "main");
git("fetch", "github", "main");
const sha = git("rev-parse", "origin/main");
const previous = git("merge-base", "github/main", sha);
requireThat(
  git("rev-parse", "github/main^{tree}") ===
    git("rev-parse", previous + "^{tree}"),
  "Published files diverged. Inspect the mirror.",
);
if (previous === sha) {
  console.log("The current snapshot is already published.");
  process.exit(0);
}
const response = await fetch(
  new URL(
    "/api/v1/repos/HimPromProekt/AgentGate/commits/" + sha + "/status",
    GITEA_URL,
  ),
  {
    redirect: "error",
    headers: { Authorization: "token " + GITEA_TOKEN },
  },
);
requireThat(response.ok, "Cannot read Gitea checks.");
const status = await response.json();
requireThat(
  status.sha === sha &&
    status.state === "success" &&
    status.statuses.some(
      (item) => item.context === context && item.status === "success",
    ),
  "Wait for successful Gitea main CI.",
);
const branch = "publish/" + sha.slice(0, 12);
console.log("Checked Gitea source", sha);
if (process.argv.includes("--publish")) {
  git("push", "github", sha + ":refs/heads/" + branch);
  execFileSync(
    "gh",
    [
      "pr",
      "create",
      "--draft",
      "--repo",
      target,
      "--head",
      branch,
      "--base",
      "main",
      "--title",
      "Publish AgentGate Workbench " + sha.slice(0, 12),
      "--body",
      "Checked Gitea source commit " +
        sha +
        ". Publication only. Keep the source history with a merge commit.",
    ],
    { stdio: "inherit" },
  );
} else {
  console.log("Dry run. Review the commits below before using --publish.");
  console.log(git("log", "--oneline", previous + ".." + sha));
}
