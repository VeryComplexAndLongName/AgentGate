import { defineConfig } from "@playwright/test";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const port = Number(process.env.AGENTGATE_TEST_PORT || 18787);
if (!Number.isInteger(port) || port < 1024 || port > 65535)
  throw Error("Invalid test port");
const baseURL = "http://127.0.0.1:" + port;
const dir = (process.env.AGENTGATE_TEST_DATA ??= mkdtempSync(
  join(tmpdir(), "agentgate-test-"),
));
export default defineConfig({
  testDir: "./tests",
  use: { baseURL },
  webServer: {
    command: `"${join(process.cwd(), "bin", process.platform === "win32" ? "agentgate.exe" : "agentgate")}" -port ${port} -gitea https://git.example.test -root "${process.cwd()}" -codex-socket "${join(dir, "test.sock")}" -data "${dir}"`,
    url: baseURL + "/api/v1/health",
  },
});
