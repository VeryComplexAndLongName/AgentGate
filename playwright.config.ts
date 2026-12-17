import { defineConfig } from "@playwright/test";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const baseURL = "http://127.0.0.1:18787";
const dir = (process.env.AGENTGATE_TEST_DATA ??= mkdtempSync(
  join(tmpdir(), "agentgate-test-"),
));
export default defineConfig({
  testDir: "./tests",
  use: { baseURL },
  webServer: {
    command: `"${join(process.cwd(), "bin", process.platform === "win32" ? "agentgate.exe" : "agentgate")}" -port 18787 -gitea https://git.example.test -root "${process.cwd()}" -codex-socket "${join(dir, "test.sock")}" -data "${dir}"`,
    url: baseURL + "/api/v1/health",
  },
});
