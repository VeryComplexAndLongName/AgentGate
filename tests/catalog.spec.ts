import { readFileSync } from "node:fs";
import { test, expect } from "@playwright/test";

test("save, reopen and forget a directory on desktop and mobile", async ({
  page,
  browser,
}) => {
  test.setTimeout(120000);
  page.setDefaultTimeout(15000);
  // Password hashing can take longer than a UI assertion on a busy runner.
  async function openWorkspaces() {
    const link = page.getByRole("link", { name: "Workspaces", exact: true });
    if (!(await link.isVisible()))
      await page.getByRole("link", { name: "AgentGate Workbench" }).click();
    await link.click();
  }
  const passwordResponse = (path: string) =>
    page.waitForResponse(
      (r) =>
        r.request().method() === "POST" &&
        new URL(r.url()).pathname === "/api/v1/" + path,
    );
  await page.goto("/");
  await page
    .getByLabel("Setup code")
    .fill(
      readFileSync(
        process.env.AGENTGATE_TEST_DATA + "/setup-code",
        "utf8",
      ).trim(),
    );
  await page.getByLabel("Username").fill("owner");
  await page.getByLabel("New password").fill("testing-ui-owner");
  const setup = passwordResponse("auth/setup");
  await page.getByRole("button", { name: "Create owner account" }).click();
  expect((await setup).ok()).toBe(true);
  await expect(page.getByText("No workspaces yet")).toBeVisible({
    timeout: 15000,
  });
  await expect(page.locator(".server-build")).toContainText(
    "v0.5.0-preview / build",
  );
  const menu = page.getByRole("navigation", { name: "Main" });
  const weights = () =>
    menu
      .locator("a,button,span,small")
      .evaluateAll((items) =>
        items.map((item) => getComputedStyle(item).fontWeight),
      );
  expect(new Set(await weights())).toEqual(new Set(["400"]));
  await page.getByRole("button", { name: "Collapse menu" }).click();
  await page.getByRole("link", { name: "Tasks", exact: true }).click();
  await expect(page.getByText("No tasks yet")).toBeVisible();
  await page.getByRole("button", { name: "Expand menu" }).click();
  await openWorkspaces();
  const phone = await browser.newPage({
    viewport: { width: 360, height: 740 },
  });
  await phone.clock.install();
  await phone.goto("/");
  await phone.getByLabel("Username").fill("owner");
  await phone.getByLabel("Password", { exact: true }).fill("testing-ui-owner");
  await phone.getByRole("button", { name: "Sign in" }).click();
  await expect(phone.getByText("No workspaces yet")).toBeVisible({
    timeout: 15000,
  });
  await page.getByRole("button", { name: "Clone repository" }).click();
  const clone = page.getByRole("dialog");
  await clone
    .getByLabel("Repository URL or owner/repository")
    .fill("https://gitlab.com/org/sub/demo.git");
  await expect(clone.getByLabel("Provider")).toHaveValue("https://gitlab.com");
  await clone.getByLabel("Provider").selectOption("https://github.com");
  await clone
    .getByLabel("Repository URL or owner/repository")
    .fill("https://unsupported.invalid/org/repo");
  await clone.getByRole("button", { name: "Clone", exact: true }).click();
  await expect(clone.getByRole("alert")).toBeVisible();
  await clone.getByRole("button", { name: "Cancel" }).click();
  await page.getByRole("button", { name: "Add workspace" }).click();
  const modal = page.getByRole("dialog");
  await modal.locator("input").fill("invalid");
  await modal.getByRole("button", { name: "Add workspace" }).click();
  await expect(modal.getByRole("alert")).toBeVisible();
  await modal.locator("input").fill(process.cwd() + "/web");
  await modal.locator("select").selectOption("claude");
  await modal.getByRole("button", { name: "Add workspace" }).click();
  await expect(page.getByText("Claude Code", { exact: true })).toBeVisible();
  await phone.clock.fastForward(30000);
  await expect(phone.getByText("Claude Code", { exact: true })).toBeVisible({
    timeout: 12000,
  });
  await expect(
    phone.getByRole("button", { name: "Use dark theme" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Use dark theme" }).click();
  expect(new Set(await weights())).toEqual(new Set(["400"]));
  await page.setViewportSize({ width: 360, height: 740 });
  await page.reload();
  await expect(
    page.getByRole("button", { name: "Use light theme" }),
  ).toBeVisible();
  await expect(page.getByText("Claude Code", { exact: true })).toBeVisible();
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(360);
  let savedMode = false;
  let committed = false,
    pushed = false;
  const url = "https://github.com/example/demo.git";
  await page.route("**/api/v1/workspaces/*/git", (route) => {
    const data = route.request().postDataJSON();
    if (data.action === "diff")
      return route.fulfill({ json: { diff: "+updated line" } });
    if (data.action === "commit") {
      expect(data.paths).toEqual(["selected.txt"]);
      expect(data.name).toBe("Test author");
      committed = true;
    }
    if (data.action === "push") {
      expect(data).toMatchObject({
        branch: "test",
        confirm: true,
        url,
        ...(savedMode ? {} : { token: "test-write-token" }),
        remote: "origin",
        head: "abc1234",
      });
      if (savedMode) expect(data).not.toHaveProperty("token");
      pushed = true;
    }
    return route.fulfill({
      json: {
        branch: "test",
        branches: ["main", "test"],
        head: committed ? "abc1234" : "abc1111",
        files: [
          ...(committed ? [] : [{ path: "selected.txt", code: " M" }]),
          { path: "untouched", code: "A " },
        ],
        remotes: [
          {
            name: "origin",
            url,
            known: true,
            ahead: committed ? 1 : 0,
            behind: 0,
          },
        ],
        notice: pushed ? "Push completed." : "",
      },
    });
  });
  await page.getByRole("button", { name: "Git in web" }).click();
  await modal
    .getByRole("button", { name: "selected.txt", exact: true })
    .click();
  await expect(modal.getByText("+updated line")).toBeVisible();
  await modal.getByRole("checkbox", { name: "Include selected.txt" }).check();
  await modal.getByLabel("Author name").fill("Test author");
  await modal.getByLabel("Author email").fill("author@example.test");
  await modal.getByLabel("Commit message").fill("Update file");
  await page.screenshot({ path: test.info().outputPath("git-mobile.png") });
  await modal.getByRole("button", { name: /^Commit selected/ }).click();
  await expect(modal.getByRole("button", { name: "Pull" })).toBeDisabled();
  await modal
    .getByLabel("Access token", { exact: true })
    .fill("test-write-token");
  page.once("dialog", async (d) => {
    expect(d.message()).toContain(url);
    await d.dismiss();
  });
  await modal.getByRole("button", { name: "Push", exact: true }).click();
  expect(pushed).toBe(false);
  page.once("dialog", (d) => d.accept());
  await modal.getByRole("button", { name: "Push", exact: true }).click();
  await expect(modal.getByText("Push completed.")).toBeVisible();
  await expect(modal.getByLabel("Access token", { exact: true })).toHaveValue(
    "",
  );
  await modal.getByRole("button", { name: "Close" }).click();
  await page.getByRole("link", { name: "Settings" }).click();
  const gitAccount = page.getByRole("region", { name: "GitHub" });
  const gitea = page.getByRole("region", { name: "Gitea", exact: true });
  const gitlab = page.getByRole("region", { name: "GitLab", exact: true });
  await gitlab.getByRole("button", { name: "Add GitLab credentials" }).click();
  await modal
    .getByLabel("Access token", { exact: true })
    .fill("sample-lab-token");
  await modal.getByRole("button", { name: "Save credentials" }).click();
  await expect(
    gitlab.getByLabel("Automatically use GitLab credentials"),
  ).toBeChecked();
  await gitlab.getByText("Chat permissions").click();
  await expect(
    gitlab.getByLabel("Create, edit and close MRs"),
  ).not.toBeChecked();
  await gitlab
    .getByRole("button", { name: "Delete GitLab credentials" })
    .click();
  await modal.getByRole("button", { name: "Delete credentials" }).click();
  await expect(
    gitlab.getByRole("button", { name: "Add GitLab credentials" }),
  ).toBeVisible();
  const editServer = gitea.getByRole("button", { name: "Edit Gitea server" });
  await editServer.click();
  await modal.getByLabel("Server address").fill("git.example.org");
  await modal.getByLabel("Port", { exact: true }).fill("65536");
  await modal.getByRole("button", { name: "Save server" }).click();
  await expect(modal.getByRole("alert")).toBeVisible();
  await modal.getByLabel("Port", { exact: true }).fill("3001");
  await modal.getByLabel("Protocol").selectOption("http");
  await expect(modal.getByText(/HTTP is unencrypted/)).toBeVisible();
  await modal.getByRole("button", { name: "Save server" }).click();
  await expect(gitea.getByText("http://git.example.org:3001")).toBeVisible();
  await page.reload();
  await expect(gitea.getByText("http://git.example.org:3001")).toBeVisible();
  await editServer.click();
  await modal.getByLabel(/Restore default/).check();
  await modal.getByRole("button", { name: "Save server" }).click();
  await expect(gitea.getByText("https://git.example.test")).toBeVisible();
  await gitea.getByRole("button", { name: "Add Gitea credentials" }).click();
  await modal.getByLabel("Git username").fill("demo");
  await modal.getByLabel("Access token", { exact: true }).fill("test-only");
  await modal.getByRole("button", { name: "Save credentials" }).click();
  await page.route("**/api/v1/settings/git/*/check", async (route) => {
    const req = route.request();
    const github = req.url().includes("/github/");
    expect(req.method()).toBe("POST");
    expect(req.postDataJSON()).toEqual({
      origin: github ? "https://github.com" : "https://git.example.test",
      repository: github ? "team/app" : "",
    });
    await route.fulfill({
      json: github
        ? {
            token: "valid",
            read: "allowed",
            write: "denied",
            groups: { pulls: { read: "allowed", write: "unknown" } },
          }
        : { token: "invalid", read: "unknown", write: "unknown" },
    });
  });
  const testConnection = gitea.getByRole("button", {
    name: "Test Gitea connection",
  });
  await expect(testConnection).toBeEnabled();
  await testConnection.press("Enter");
  await modal.getByRole("button", { name: "Test connection" }).click();
  await expect(modal.getByText("Invalid", { exact: true })).toBeVisible();
  await expect(modal.getByText("Not checked")).toHaveCount(2);
  await modal.getByRole("button", { name: "Done" }).click();
  await gitAccount
    .getByRole("button", { name: "Add GitHub credentials" })
    .click();
  await modal.getByLabel("Git username").fill("demo-user");
  await modal
    .getByLabel("Access token", { exact: true })
    .fill("sample-account-token");
  await modal.getByRole("button", { name: "Save credentials" }).click();
  await expect(gitAccount.getByText("demo-user")).toBeVisible();
  await page.reload();
  const automatic = gitAccount.getByRole("checkbox", {
    name: /Automatically use GitHub/,
  });
  await gitAccount.getByText("Chat permissions").click();
  const comments = gitAccount.getByLabel("Post comments and review notes");
  await expect(comments).not.toBeChecked();
  await comments.click();
  await expect(comments).toBeChecked();
  await page.reload();
  await gitAccount.getByText("Chat permissions").click();
  await expect(comments).toBeChecked();
  await expect(automatic).toBeChecked();
  await automatic.click();
  await expect(automatic).not.toBeChecked();
  await gitAccount
    .getByRole("button", { name: "Test GitHub connection" })
    .click();
  const repository = modal.getByLabel("Repository (optional)");
  await repository.fill("team/app");
  await repository.press("Enter");
  await expect(modal.getByRole("definition")).toHaveText([
    "Valid",
    "Allowed",
    "Unavailable",
  ]);
  await expect(
    modal.getByRole("row", { name: /Pull requests Allowed Unverified/ }),
  ).toBeVisible();
  await repository.fill("team/other");
  await expect(modal.getByRole("definition")).toHaveCount(0);
  await modal.getByRole("button", { name: "Close" }).click();
  await expect(automatic).not.toBeChecked();
  await automatic.click();
  await expect(automatic).toBeChecked();
  await expect(page.locator("body")).not.toContainText("sample-account-token");
  await gitAccount
    .getByRole("button", { name: "Replace GitHub token" })
    .click();
  await expect(modal.getByLabel("New access token")).toHaveValue("");
  await modal.getByLabel("New access token").fill("replacement-test-only");
  await modal.getByRole("button", { name: "Replace token" }).click();
  await expect(page.getByText("GitHub credentials saved.")).toBeVisible();
  await page.evaluate(() =>
    Object.defineProperty(navigator, "clipboard", {
      value: {
        writeText: async (value: string) => {
          if (value !== "replacement-test-only")
            throw new Error("incorrect test value");
        },
      },
    }),
  );
  await gitAccount.getByRole("button", { name: "Copy GitHub token" }).click();
  await modal.getByLabel("AgentGate owner password").fill("testing-ui-owner");
  const copied = passwordResponse("settings/git/github/copy");
  await modal.getByRole("button", { name: "Copy token" }).click();
  expect((await copied).ok()).toBe(true);
  await expect(page.getByText(/token copied to the clipboard/)).toBeVisible();
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(360);
  await page.screenshot({ path: test.info().outputPath("settings.png") });
  await gitea.getByRole("button", { name: "Delete Gitea credentials" }).click();
  await modal.getByRole("button", { name: "Delete credentials" }).click();
  await expect(gitea.getByText("No token saved")).toBeVisible();
  await openWorkspaces();
  await page.getByRole("button", { name: "Clone repository" }).click();
  await expect(modal.getByText(/Using saved GitHub/)).toBeVisible();
  await modal.getByRole("button", { name: "Cancel" }).click();
  await page.getByRole("button", { name: "Git in web" }).click();
  await modal.getByRole("button", { name: "Sync", exact: true }).click();
  await expect(modal.getByText(/Using saved GitHub/)).toBeVisible();
  savedMode = true;
  pushed = false;
  page.once("dialog", (d) => d.accept());
  await modal.getByRole("button", { name: "Push", exact: true }).click();
  await expect.poll(() => pushed).toBe(true);
  await modal.getByRole("button", { name: "Close" }).click();
  await page.getByRole("link", { name: "Settings" }).click();
  await gitAccount
    .getByRole("button", { name: "Delete GitHub credentials" })
    .click();
  await modal.getByRole("button", { name: "Delete credentials" }).click();
  await expect(gitAccount.getByText("No token saved")).toBeVisible();
  await openWorkspaces();
  await page.getByRole("button", { name: /^Forget / }).click();
  await modal.getByRole("button", { name: "Forget" }).click();
  await expect(page.getByText("No workspaces yet")).toBeVisible();
  await phone.clock.fastForward(30000);
  await expect(phone.getByText("No workspaces yet")).toBeVisible({
    timeout: 12000,
  });
  await phone.getByRole("link", { name: "Users" }).click();
  await page.getByRole("link", { name: "Agents", exact: true }).click();
  await expect(page.getByText("OpenAI Codex")).toBeVisible();
  await expect(page.getByText("Claude Code", { exact: true })).toBeVisible();

  await page.getByRole("link", { name: "Users" }).click();
  await page.getByLabel("Username").fill("reader");
  await page.getByLabel("New password").fill("temporary-test-reader");
  const created = passwordResponse("users");
  await page.getByRole("button", { name: "Add viewer" }).click();
  expect((await created).ok()).toBe(true);
  await expect(
    phone.getByRole("button", { name: "Disable reader" }),
  ).toBeVisible({ timeout: 12000 });
  await page.getByRole("button", { name: "Disable reader" }).click();
  await expect(page.getByText("Disabled")).toBeVisible();
  await expect(
    phone.getByRole("button", { name: "Enable reader" }),
  ).toBeVisible({ timeout: 12000 });
  await phone.close();
  await page.getByLabel("Username").fill("coder");
  await page.getByLabel("New password").fill("temporary-test-coder");
  await page
    .getByRole("combobox", { name: "Role", exact: true })
    .selectOption("developer", { timeout: 10000 });
  await page.getByRole("button", { name: "Add developer" }).click();
  await expect(page.getByLabel("Role for coder")).toHaveValue("developer");
  const dev = await browser.newPage({ viewport: { width: 360, height: 740 } });
  await dev.goto("/");
  await dev.getByLabel("Username").fill("coder");
  await dev
    .getByLabel("Password", { exact: true })
    .fill("temporary-test-coder");
  await dev.getByRole("button", { name: "Sign in" }).click();
  await dev
    .getByRole("button", { name: "Add workspace" })
    .click({ timeout: 15000 });
  await dev.getByLabel("Workspace name").fill("private-project");
  await dev
    .getByRole("dialog")
    .getByRole("button", { name: "Add workspace" })
    .click();
  await dev.getByRole("link", { name: "Chat in private-project" }).click();
  await expect(
    dev.getByText("No coding agents are available on this server."),
  ).toBeVisible();
  await expect(dev.getByRole("link", { name: "Agent settings" })).toBeVisible();
  await dev.route("**/api/v1/agents", (r) =>
    r.fulfill({
      json: [
        { id: "deepseek", name: "DeepSeek", available: true },
        { id: "codex", name: "OpenAI Codex", available: true },
      ],
    }),
  );
  await dev.route("**/api/v1/codex", (route) =>
    route.fulfill({ json: { account: {} } }),
  );
  await dev.reload();
  await expect(dev.getByLabel("Coding agent")).toHaveValue("deepseek");
  await expect(
    dev.getByText("Ask the owner to configure DeepSeek."),
  ).toBeVisible();
  await dev.getByLabel("Coding agent").selectOption("codex");
  await expect(
    dev.getByRole("button", { name: "Sign in with ChatGPT" }),
  ).toBeVisible();
  await dev.getByRole("link", { name: "Settings", exact: true }).click();
  await expect(dev.getByRole("region", { name: "DeepSeek" })).toBeVisible();
  await expect(
    dev.getByRole("button", { name: "Set OpenAI project key" }),
  ).toHaveCount(0);
  await expect(
    dev.getByRole("button", { name: "Add DeepSeek credentials" }),
  ).toHaveCount(0);
  await expect(dev.getByRole("region", { name: "GitHub" })).toHaveCount(0);
  await expect(dev.getByRole("link", { name: "Users" })).toHaveCount(0);
  await dev.getByRole("link", { name: "All tasks", exact: true }).click();
  await expect(dev.getByText("No tasks yet")).toBeVisible();
  await dev.close();
  await openWorkspaces();
  await expect(page.getByText("private-project")).toHaveCount(0);
  await page.getByRole("button", { name: "Add workspace" }).click();
  await modal.locator("input").fill(process.cwd() + "/web");
  await modal.getByRole("button", { name: "Add workspace" }).click();
  await page.getByRole("link", { name: "Settings" }).click();
  await page.getByRole("button", { name: "Set OpenAI project key" }).click();
  await page
    .getByLabel("OpenAI project key", { exact: true })
    .fill("fake-project-key");
  await page.getByRole("button", { name: "Save project key" }).click();
  await expect(
    page.getByText("Shared project key saved.", { exact: false }),
  ).toBeVisible();
  await page.reload();
  await expect(
    page.getByText("Shared project key saved.", { exact: false }),
  ).toBeVisible();
  page.once("dialog", (d) => d.accept());
  await page.getByRole("button", { name: "Delete OpenAI project key" }).click();
  await expect(
    page.getByText("No project key configured.", { exact: false }),
  ).toBeVisible();
  const ds = page.getByRole("region", { name: "DeepSeek" });
  await ds.getByRole("button", { name: "Add DeepSeek credentials" }).click();
  await modal.getByLabel("DeepSeek API key").fill("fake-key-for-browser-test");
  await modal.getByRole("button", { name: "Save credentials" }).click();
  await expect(ds.getByText("DeepSeek token", { exact: true })).toBeVisible();
  await expect(ds).not.toContainText("fake-key-for-browser-test");
  await openWorkspaces();
  await page.route("**/api/v1/agents", (r) =>
    r.fulfill({
      json: [
        { id: "codex", name: "OpenAI Codex", available: true },
        { id: "deepseek", name: "DeepSeek", available: true },
      ],
    }),
  );
  await page.reload();
  let connected = false;
  await page.route("**/api/v1/codex/login", (route) => {
    connected = true;
    return route.fulfill({
      json: {
        device: {
          verificationUrl: "https://auth.openai.com/",
          userCode: "demo",
        },
      },
    });
  });
  await page.route("**/api/v1/codex", (route) =>
    !connected
      ? route.fulfill({ json: { account: { type: "" } } })
      : route.fulfill({
          json: {
            account: { type: "chatgpt" },
            models: [
              {
                model: "test",
                displayName: "Test model",
                defaultReasoningEffort: "low",
                supportedReasoningEfforts: [
                  { reasoningEffort: "low" },
                  { reasoningEffort: "high" },
                ],
              },
            ],
          },
        }),
  );
  const preferences: Record<string, { model: string; effort: string }> = {
    deepseek: { model: "deepseek-v4-pro", effort: "low" },
    codex: { model: "test", effort: "high" },
  };
  let preferredAgent = "";
  await page.route("**/api/v1/preferences/agent", (route) => {
    preferredAgent = route.request().postDataJSON().agent;
    return route.fulfill({ status: 204 });
  });
  await page.route("**/api/v1/preferences/models", (route) => {
    if (route.request().method() === "PUT") {
      const { provider, model, effort } = route.request().postDataJSON();
      preferences[provider] = { model, effort };
      return route.fulfill({ status: 204 });
    }
    return route.fulfill({ json: { ...preferences, agent: preferredAgent } });
  });
  let deepStarted = false;
  let started = false,
    approved = false;
  await page.route("**/api/v1/chats", async (route) => {
    if (route.request().method() === "POST") {
      const data = route.request().postDataJSON();
      if (data.provider === "deepseek") {
        expect(data).toMatchObject({
          model: "deepseek-v4-pro",
          effort: "high",
          message: "Check build",
        });
        expect(data.connection).toBeUndefined();
        deepStarted = true;
        return route.fulfill({ status: 202, json: { id: 6 } });
      }
      expect(data).toMatchObject({
        model: "test",
        connection: "subscription",
        effort: "high",
        message: "Run\ntests",
      });
      started = true;
      return route.fulfill({ status: 202, json: { id: 5 } });
    }
    return route.fulfill({
      json: deepStarted
        ? [
            {
              id: 6,
              workspace: 2,
              title: "Check build",
              provider: "deepseek",
              model: "deepseek-v4-pro",
              effort: "high",
              status: "completed",
            },
          ]
        : started
          ? [
              {
                id: 5,
                workspace: 2,
                title: "Run tests",
                status: approved ? "completed" : "running",
                model: "test",
                effort: "high",
              },
            ]
          : [],
    });
  });
  await page.route("**/api/v1/chats/5/events?*", (route) => {
    const after = Number(
      new URL(route.request().url()).searchParams.get("after"),
    );
    return route.fulfill({
      json: {
        status: approved ? "completed" : "running",
        pending: approved
          ? null
          : { id: "a", kind: "command", detail: "go test" },
        events: [
          { id: 1, kind: "user", body: "Run tests", created: 1 },
          ...(approved
            ? [
                { id: 2, kind: "delta", body: "Tests", created: 2 },
                { id: 3, kind: "assistant", body: "Tests passed", created: 3 },
              ]
            : []),
        ].filter((e) => e.id > after),
      },
    });
  });
  await page.route("**/api/v1/chats/5/decision", (route) => {
    expect(route.request().postDataJSON()).toEqual({ id: "a", accept: true });
    approved = true;
    return route.fulfill({ status: 204 });
  });
  await page.route("**/api/v1/settings/openai", (route) =>
    route.fulfill({ json: { saved: true, enabled: true } }),
  );
  const openChat = page.getByRole("link", { name: /^Chat in/ });
  await openChat.click();
  await expect(openChat).toHaveCount(0);
  const agent = page.getByLabel("Coding agent");
  await expect(agent).toHaveValue("deepseek");
  await agent.selectOption("codex");
  const connection = page.getByRole("combobox", { name: "Codex connection" });
  await expect(connection).toHaveValue("subscription");
  await expect(connection.locator('option[value="project"]')).toBeEnabled();
  await page.getByLabel("Message", { exact: true }).fill("Draft");
  await connection.selectOption("project");
  await expect(connection).toHaveValue("project");
  await expect(page.getByLabel("Message", { exact: true })).toHaveValue(
    "Draft",
  );
  await page.getByRole("button", { name: "New chat", exact: true }).click();
  await expect(agent).toHaveValue("codex");
  await expect(connection).toHaveValue("subscription");
  await expect(page.getByLabel("Message", { exact: true })).toHaveValue(
    "Draft",
  );
  await page.getByRole("button", { name: "Git in web" }).click();
  await expect(modal.getByText("untouched")).toBeVisible();
  await modal.getByRole("button", { name: "Close" }).click();
  const input = page.getByLabel("Message", { exact: true });
  await input.fill("Run");
  await input.press("Shift+Enter");
  await input.pressSequentially("tests");
  await expect(input).toHaveValue("Run\ntests");
  await page.getByRole("link", { name: "Tasks", exact: true }).click();
  await page.goBack();
  await expect(input).toHaveValue("Run\ntests");
  await expect(page.getByRole("combobox", { name: "Model" })).toHaveCount(0);
  await page.getByRole("button", { name: "Sign in with ChatGPT" }).click();
  await expect(page.getByText("Open OpenAI sign-in")).toBeVisible();
  await expect(page.getByRole("button", { name: /^Model -/ })).toBeVisible({
    timeout: 10000,
  });
  await expect(input).toHaveValue("Run\ntests");
  await expect(
    page.getByRole("button", { name: "Reasoning effort - high" }),
  ).toBeVisible();
  await page.getByRole("button", { name: /^Model -/ }).click();
  await expect(page.getByRole("dialog", { name: "Model" })).toBeInViewport({
    ratio: 1,
  });
  await page.getByRole("button", { name: "Test model", exact: true }).click();
  await page.getByRole("button", { name: /^Reasoning effort -/ }).click();
  await page.getByRole("button", { name: "high", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "Send message" }),
  ).toBeEnabled();
  await expect.poll(() => preferences.codex.effort).toBe("high");
  await input.press("Enter");
  await expect(page.getByText("Waiting for you")).toBeVisible();
  await expect(connection).toHaveCount(0);
  await page.reload();
  await page.getByRole("button", { name: "Allow once" }).click();
  await expect(page.getByText("Tests passed")).toBeVisible();
  await expect(agent).toHaveValue("codex");
  await expect(agent).toBeDisabled();
  await expect(page.locator("article")).toHaveCount(2);
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(360);
  await page.screenshot({ path: test.info().outputPath("mobile.png") });
  await page.route("**/api/v1/chats/6/events**", (route) =>
    route.fulfill({
      json: {
        status: "completed",
        pending: null,
        events: [
          { kind: "assistant", body: "Build checked", id: 1, created: 1 },
        ],
      },
    }),
  );
  await page.getByRole("button", { name: "New chat" }).click();
  await expect(agent).toBeEnabled();
  await expect(agent).toHaveValue("codex");
  await agent.selectOption("deepseek");
  await expect(connection).toHaveCount(0);
  await expect(page.getByText("DeepSeek worker unavailable.")).toBeVisible();
  await page.route("**/api/v1/settings/deepseek", (route) =>
    route.fulfill({
      json: { saved: true, updated: 1, enabled: true, unavailable: false },
    }),
  );
  await agent.selectOption("codex");
  await agent.selectOption("deepseek");
  await expect(
    page.getByRole("button", { name: "Model - DeepSeek V4 Pro" }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Reasoning effort - low" }),
  ).toBeVisible();
  await page.getByRole("button", { name: /^Model - DeepSeek/ }).click();
  await page
    .getByRole("button", { name: "DeepSeek V4 Pro", exact: true })
    .click();
  await expect.poll(() => preferences.deepseek.effort).toBe("high");
  await page.reload();
  await expect(
    page.getByRole("button", { name: "Model - DeepSeek V4 Pro" }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Reasoning effort - high" }),
  ).toBeVisible();
  await input.fill("Check build");
  await input.press("Enter");
  await expect(page.getByText("Build checked")).toBeVisible();
  await expect(agent).toBeDisabled();
  await expect(agent).toHaveValue("deepseek");
  await expect(page.locator("article strong")).toHaveText("DeepSeek");
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(360);
  await page.screenshot({ path: test.info().outputPath("deepseek.png") });
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.getByRole("button", { name: "Use light theme" }).click();
  await page.screenshot({ path: test.info().outputPath("desktop.png") });
  let cloned = false;
  await page.route("**/api/v1/clone", (route) => {
    if (route.request().method() === "POST") {
      expect(route.request().postDataJSON()).toEqual({
        source: "https://git.example.test/team/project.git",
        folder: "server-project",
        username: "reader",
        token: "test-only",
      });
      cloned = true;
      return route.fulfill({
        status: 202,
        json: { state: "running", folder: "server-project" },
      });
    }
    return route.fulfill({
      json: {
        enabled: true,
        gitea: "https://git.example.test",
        relay: true,
        job: cloned
          ? {
              state: "completed",
              folder: "server-project",
              workspace: {
                id: 3,
                agent: "codex",
                path: "/projects/server-project",
              },
            }
          : { state: "" },
      },
    });
  });
  await openWorkspaces();
  await page.getByRole("button", { name: "Clone repository" }).click();
  await clone
    .getByLabel("Repository URL or owner/repository")
    .fill("https://git.example.test/team/project.git");
  await expect(clone.getByLabel("Provider")).toHaveValue(
    "https://git.example.test",
  );
  await clone.getByLabel("Server folder (optional)").fill("server-project");
  await clone.getByText("Private repository").click();
  await clone.getByLabel("Git username").fill("reader");
  await clone.getByLabel("Read access token").fill("test-only");
  await clone.getByRole("button", { name: "Clone", exact: true }).click();
  await expect(
    page.getByRole("link", { name: "Open server-project" }),
  ).toHaveAttribute("href", "#chat/new-3");
});
