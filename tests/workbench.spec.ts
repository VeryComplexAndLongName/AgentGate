import { test, expect } from "@playwright/test";

test("server layout, project checks and deployment review", async ({
  page,
}) => {
  page.on("pageerror", (error) => {
    throw error;
  });
  const report = {
    platform: "linux",
    os: "Ubuntu",
    arch: "amd64",
    cores: 4,
    load: 0.5,
    memory: 8 * 2 ** 30,
    available: 4 * 2 ** 30,
    free: 12 * 2 ** 30,
    root: "/srv/projects",
    rootOK: true,
    checked: Date.now(),
    tools: {
      "OpenSpec CLI": true,
      "Workbench CLI": true,
      "Node.js": true,
      Bubblewrap: true,
    },
  };
  const project = {
    state: "missing",
    changes: [] as string[],
    harness: false,
    author: "Test <test@localhost>",
    agents: ["codex", "deepseek"],
  };
  const service: Record<string, unknown> = {
    "auth/me": { user: { id: 1, owner: true, name: "owner" } },
    health: { version: "0.5.0-preview", build: "test" },
    agents: [{ id: "codex", name: "OpenAI Codex", available: true }],
    workspaces: [{ id: 1, path: "/srv/projects/example", agent: "codex" }],
    "settings/git": [],
    "settings/deepseek": { saved: false, enabled: false },
    resources: report,
    clone: { enabled: true, job: {} },
    tasks: { items: [], active: [], next: 0 },
    chats: [],
    codex: { account: { type: "chatgpt" }, models: [] },
    "workspaces/1/openspec": { project, branch: "main", head: "test" },
    "workspaces/1/openspec/stages/13": {
      status: "completed",
      result: {
        task: 13,
        head: "test",
        branch: "main",
        notice: "Review verdict: ready",
        preview: { stage: "review", change: "test-plan", edits: null },
      },
    },
    "workspaces/1/openspec/stages/12": {
      status: "completed",
      result: {
        task: 12,
        head: "test",
        branch: "main",
        notice: "Review the proposed plan",
        preview: {
          stage: "plan",
          change: "test-plan",
          edits: [
            {
              path: "openspec/changes/test-plan/tasks.md",
              before: "Task",
              after: "Revised task",
            },
          ],
        },
      },
    },
  };
  await page.route("**/api/v1/**", (r) => {
    const key = new URL(r.request().url()).pathname.slice(8);
    if (key === "workspaces/1/openspec" && r.request().method() === "POST") {
      if (r.request().postDataJSON().action === "update") {
        expect(r.request().postDataJSON()).toEqual({
          action: "update",
          confirm: true,
          branch: "main",
          head: "test",
          agent: "deepseek",
          change: "test-plan",
          note: "Review the criteria",
          reviewed: false,
          paths: [],
        });
        return r.fulfill({
          status: 202,
          json: { task: 12, status: "running" },
        });
      }
      if (r.request().postDataJSON().action === "write") {
        expect(r.request().postDataJSON()).toEqual({
          action: "write",
          confirm: true,
          branch: "main",
          head: "test",
          reviewed: true,
          task: 12,
        });
        return r.fulfill({ json: service[key] });
      }
      expect(r.request().postDataJSON()).toEqual({
        action: "init",
        confirm: true,
        branch: "main",
        head: "test",
      });
      project.state = "ready";
    }
    return r.fulfill({ json: service[key] || {} });
  });
  await page.setViewportSize({ width: 1440, height: 951 });
  await page.goto("/#workspaces");
  const nav = page.getByRole("navigation", { name: "Main" });
  await expect(nav.getByText("Servers")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Agent chat" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "OpenSpec", exact: true }),
  ).toBeVisible();
  const chat = await page.locator(".chat").boundingBox(),
    panel = await page.locator(".workspace-list").boundingBox();
  expect(chat!.width).toBeGreaterThan(panel!.width);
  expect(panel!.y).toBe(chat!.y);
  expect(panel!.x).toBeGreaterThan(chat!.x + chat!.width);
  const editor = page
    .locator(".workspace-list")
    .getByRole("button", { name: "Open in VS Code: example" });
  await expect(editor).toHaveCount(0);
  service.health = { version: "0.5.0-preview", build: "test", editor: true };
  await page.reload();
  await expect(editor).toBeVisible();
  const withAgents = page
    .locator(".workspace-list")
    .getByRole("button", { name: "Open in VS Code with agents: example" });
  await expect(withAgents).toBeVisible();
  page.once("dialog", (dialog) => dialog.dismiss());
  await withAgents.click();
  const trust = page.getByRole("checkbox", {
    name: "Trust this repository in VS Code",
  });
  await expect(trust).toBeChecked();
  await page.route("**/api/v1/workspaces/1/editor/trust", (route) => {
    const { trusted } = route.request().postDataJSON();
    service.workspaces = [
      {
        id: 1,
        path: "/srv/projects/example",
        agent: "codex",
        editorTrusted: trusted,
      },
    ];
    return route.fulfill({ status: 204 });
  });
  await trust.click();
  await expect(trust).not.toBeChecked();
  await expect(withAgents).toHaveCount(0);
  await page.reload();
  await expect(trust).not.toBeChecked();
  await trust.click();
  await expect(trust).toBeChecked();
  await page.route("**/api/v1/workspaces/1/editor", (route) =>
    route.fulfill({ status: 201, json: { ticket: "test-grant" } }),
  );
  await page.context().route("http://127.0.0.2:*/open", (route) => {
    expect(route.request().method()).toBe("POST");
    expect(route.request().postData()).toBe("ticket=test-grant");
    return route.fulfill({ contentType: "text/html", body: "Editor" });
  });
  const popup = page.waitForEvent("popup");
  await editor.click();
  const tab = await popup;
  await expect(tab.getByText("Editor")).toBeVisible();
  await tab.close();
  page.once("dialog", (dialog) => dialog.accept());
  const grant = page.waitForRequest("**/api/v1/workspaces/1/editor");
  const agentTab = page.waitForEvent("popup");
  await withAgents.click();
  expect((await grant).postDataJSON()).toEqual({ agents: true });
  await (await agentTab).close();
  const hero = page.locator(".workspace-page .hero");
  await expect(hero.locator(".workspace-summary a span:last-child")).toHaveText(
    ["1", "0", "1/1"],
  );
  expect((await hero.boundingBox())!.height).toBe(124);
  await expect(hero.locator(".art")).toBeVisible();
  await page.screenshot({ path: test.info().outputPath("workspace.png") });
  await hero.locator(".workspace-summary a span:last-child").nth(1).click();
  const status = page.getByLabel("Task status");
  await expect(status).toHaveValue("running");
  await expect(page.getByText("No matching tasks")).toBeVisible();
  await page.reload();
  await expect(status).toHaveValue("running");
  await status.selectOption("");
  await expect(status).toHaveValue("");
  await hero.getByRole("link", { name: "Workspaces 1" }).click();
  await expect(page.locator(".workspace-list")).toBeVisible();
  await hero.getByRole("link", { name: "Agents available 1/1" }).press("Enter");
  await expect(
    page.getByRole("heading", { name: "Agents", exact: true }),
  ).toBeVisible();
  await page.getByRole("link", { name: "AgentGate Workbench" }).click();
  await page.getByRole("link", { name: "Resources", exact: true }).click();
  await expect(page.getByText("OpenSpec Workbench detected")).toBeVisible();
  await page.screenshot({ path: test.info().outputPath("resources.png") });
  report.available = 1;
  await page.getByRole("button", { name: "Check", exact: true }).click();
  await expect(
    page.getByText("Insufficient resources or missing readings"),
  ).toBeVisible();
  await page.getByRole("link", { name: "Workspace", exact: true }).click();
  await page.getByRole("link", { name: "Workspaces", exact: true }).click();
  await page.getByRole("link", { name: "OpenSpec", exact: true }).click();
  await expect(
    page.getByText("OpenSpec has not been initialized"),
  ).toBeVisible();
  page.once("dialog", (d) => d.accept());
  await page.getByRole("button", { name: "Initialize OpenSpec" }).click();
  await expect(page.getByText("Project structure detected")).toBeVisible();
  await page.screenshot({ path: test.info().outputPath("repository.png") });
  project.changes = ["test-plan"];
  await page.getByRole("button", { name: "Refresh project" }).click();
  await page.getByRole("button", { name: "Prepare run" }).click();
  await page
    .getByRole("combobox", { name: "Stage", exact: true })
    .selectOption("update");
  await page
    .getByRole("combobox", { name: "Agent", exact: true })
    .selectOption("deepseek");
  await page.getByLabel("Stage note").fill("Review the criteria");
  await page.getByRole("button", { name: "Run stage" }).click();
  await expect(page.getByText("Review the proposed plan")).toBeVisible();
  await expect(page.getByText("Revised task")).toBeVisible();
  page.once("dialog", (d) => d.accept());
  await page.getByRole("button", { name: "Apply reviewed changes" }).click();
  await expect(page.getByText("Applied to the working tree.")).toBeVisible();
  service["workspaces/1/openspec"] = {
    project,
    branch: "main",
    head: "test",
    task: 13,
  };
  await page.reload();
  await expect(page.getByText("Review verdict: ready")).toBeVisible({
    timeout: 4000,
  });
  await expect(page.getByRole("button", { name: "Prepare run" })).toBeEnabled();
  await expect(
    page.getByRole("button", { name: "Apply reviewed changes" }),
  ).toHaveCount(0);
  service["workspaces/1/openspec/stages/13"] = {
    status: "failed",
    result: {
      task: 13,
      branch: "main",
      head: "test",
      error: "Project tests failed.",
      tests: {
        status: "failed",
        package: "internal/repository",
        durationMs: 1250,
        output: "--- FAIL: TestBoundaries",
      },
    },
  };
  await page.reload();
  await expect(
    page.getByText("Go tests failed / internal/repository / 1.3 s"),
  ).toBeVisible();
  await expect(page.getByText("--- FAIL: TestBoundaries")).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Apply reviewed changes" }),
  ).toHaveCount(0);
  project.state = "invalid";
  await page.getByRole("button", { name: "Refresh project" }).click();
  await expect(page.getByText("Configuration check failed")).toBeVisible();
  await page.getByRole("link", { name: "Add server" }).click();
  await page.getByLabel("Server name").fill("Staging");
  await page.getByLabel("VM address").fill("qa.example.test");
  await page.getByLabel("SSH username").fill("deploy");
  await page.getByLabel("Authentication").selectOption("password");
  const optional = page.getByRole("checkbox", { name: /Install code-server/ });
  await expect(optional).not.toBeChecked();
  await optional.check();
  await page.getByRole("button", { name: "Check", exact: true }).click();
  await expect(page.getByText("Preflight")).toBeVisible();
  await expect(
    page.getByText(/PreferredAuthentications=password/),
  ).toBeVisible();
  await page.screenshot({ path: test.info().outputPath("deploy.png") });
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(
    page.getByText(/install-linux.sh --install.*--with-code-server/),
  ).toBeVisible();
  await page.getByRole("link", { name: "Settings" }).click();
  await page.getByRole("button", { name: "Use dark theme" }).click();
  await expect(page.getByText("Workspace storage")).toBeVisible();
  await page.screenshot({ path: test.info().outputPath("settings.png") });
  await page.getByRole("link", { name: "Manage editor" }).click();
  await expect(
    page.getByText("sudo bash install-code-server.sh --remove", {
      exact: true,
    }),
  ).toBeVisible();
  await page.getByRole("link", { name: "Help" }).click();
  await expect(page.getByRole("link", { name: "AG-SRV-002" })).toHaveAttribute(
    "href",
    /github.com/,
  );
  await page.setViewportSize({ width: 360, height: 740 });
  await page.getByRole("button", { name: "Open menu" }).click();
  await expect(nav.getByText("Servers")).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
});
