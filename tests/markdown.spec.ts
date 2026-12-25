import { test, expect } from "@playwright/test";

test("review and cancel a queued task on a phone", async ({ page }) => {
  const task = {
    id: 21,
    actor: "owner",
    chat: 2,
    kind: "codex",
    action: "turn",
    model: "test-model",
    effort: "high",
    project: "app",
    submitted: Date.now(),
    status: "queued",
    reason: "Waiting for CPU load to fall.",
  };
  await page.route("**/api/v1/**", (route) => {
    const url = new URL(route.request().url());
    const path = url.pathname.slice("/api/v1/".length);
    if (path === "tasks/21/stop") {
      task.status = "canceled";
      task.reason = "";
      return route.fulfill({ status: 204 });
    }
    if (path === "tasks") {
      const filter = url.searchParams.get("status");
      return route.fulfill({
        json: {
          items: !filter || filter === task.status ? [task] : [],
          next: 0,
          active: task.status === "queued" ? [21] : [],
        },
      });
    }
    const data: Record<string, unknown> = {
      "auth/me": { user: { id: 1, name: "owner", owner: true } },
      health: { version: "0.3.0-preview", build: "demo" },
      agents: [],
      workspaces: [],
    };
    return route.fulfill({ json: data[path] });
  });
  await page.setViewportSize({ width: 320, height: 680 });
  await page.goto("/#tasks");
  await expect(page.getByText(task.reason)).toBeVisible();
  await expect(page.getByText("test-model / high effort")).toBeVisible();
  const row = page.locator(".task-row");
  await expect(row).toHaveCSS("padding-inline-start", "12px");
  await expect(row).toHaveCSS("padding-inline-end", "12px");
  await expect(
    page.getByRole("link", { name: "Open conversation for task 21" }),
  ).toHaveAttribute("href", "#chat/2");
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    320,
  );
  page.once("dialog", (dialog) => dialog.accept());
  await page.getByRole("button", { name: "Cancel queued task 21" }).click();
  await expect(page.locator(".task-status")).toHaveText("Canceled");
  await page.getByLabel("Task status").selectOption("running");
  await expect(page.getByText("No matching tasks")).toBeVisible();
});

test("DeepSeek previews, activities, Git confirmation and reload", async ({
  page,
}) => {
  const thread = {
    id: 3,
    workspace: 1,
    provider: "deepseek",
    model: "deepseek-flash",
    effort: "high",
    status: "running",
    title: "Preview",
  };
  const data: Record<string, unknown> = {
    "auth/me": { user: { name: "owner", owner: true } },
    "settings/deepseek": { enabled: true, saved: true },
    codex: { account: { type: "" } },
    health: { platform: "linux", arch: "amd64" },
    agents: [
      { id: "codex", name: "Codex", available: true },
      { id: "deepseek", name: "DeepSeek", available: true },
    ],
    clone: { enabled: false, job: {} },
    workspaces: [{ id: 1, path: "/projects/app", agent: "codex" }],
    chats: [thread],
  };
  let approved = false;
  await page.route("**/api/v1/**", (route) => {
    const url = new URL(route.request().url()),
      path = url.pathname.slice("/api/v1/".length);
    if (path === "chats/3/decision") {
      expect(route.request().postDataJSON()).toEqual({
        id: "one",
        accept: true,
      });
      approved = true;
      thread.status = "completed";
      return route.fulfill({ status: 204 });
    }
    if (path === "chats/3/events") {
      const events = [
        ["user", "Check"],
        ["plan", "[x] First"],
        ["command", "git status"],
        ["output", "completed\nclean"],
        ["files", "write a.ts"],
        ["diff", "+const a = 1"],
        ["git", "pull origin"],
        ...(approved ? [["delta", "**All done**"]] : []),
      ]
        .map(([kind, body], i) => ({ id: i + 1, kind, body, created: 1 }))
        .filter((e) => e.id > Number(url.searchParams.get("after")));
      return route.fulfill({
        json: {
          status: thread.status,
          events,
          preview: approved ? "" : "**All**",
          pending: approved
            ? null
            : { id: "one", kind: "Git transfer", detail: "pull origin / main" },
        },
      });
    }
    return route.fulfill({ json: data[path] ?? {} });
  });
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto("/#chat/3");
  await expect(page.locator("article[aria-busy] .markdown strong")).toHaveText(
    "All",
  );
  await expect(page.locator(".activity summary strong")).toHaveText([
    "Plan",
    "Command",
    "Result",
    "Files",
    "Changes",
    "Git",
  ]);
  await page.getByText("Changes", { exact: true }).click();
  await expect(page.locator(".activity-diff .added")).toContainText(
    "const a = 1",
  );
  await page.getByRole("button", { name: /Allow once/i }).click();
  await expect(page.locator("article:not(.mine) .markdown strong")).toHaveText(
    "All done",
  );
  await expect(page.locator("article[aria-busy]")).toHaveCount(0);
  await page.reload();
  await expect(page.locator("article:not(.mine)")).toHaveCount(1);
  await expect(page.locator(".activity")).toHaveCount(6);
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(360);
});

test("format streamed and saved chat messages across window sizes", async ({
  page,
}) => {
  const thread = {
    id: 7,
    workspace: 1,
    title: "Check build",
    status: "running",
    model: "test",
    effort: "low",
  };
  const responses: Record<string, unknown> = {
    "auth/me": { user: { name: "owner", owner: true } },
    // The catalog can request clone status before the chat route mounts.
    clone: { enabled: false, job: { state: "" } },
    health: { platform: "linux", arch: "amd64" },
    agents: [
      { id: "codex", name: "Codex", available: true },
      { id: "deepseek", name: "DeepSeek", available: true },
    ],
    workspaces: [{ id: 1, path: "/projects/demo", agent: "codex" }],
    chats: [thread],
    codex: {
      account: { type: "chatgpt" },
      models: [
        {
          model: "test",
          displayName: "Test model",
          defaultReasoningEffort: "low",
        },
      ],
    },
    "settings/deepseek": { enabled: false },
  };
  const wide = "0123456789".repeat(12);
  const source = [
    "## Results",
    "",
    "**Passed** with `npm test`. [Report](https://example.test/summary)",
    "",
    "- First",
    "  - Nested",
    "- [x] Done",
    "",
    "> All checks passed",
    "",
    "| Test | Result |",
    "| --- | --- |",
    "| Build | " + wide + " |",
    "",
    "```ts",
    "const v = '<tag>'; // " + wide,
    "```",
    "",
    "```unknown-language",
    "  some <literal> & text",
    "second line",
    "```",
    "",
    "[blocked](javascript:alert(1)) ![diagram](/tracking.png) <img src='/beacon'>",
  ].join("\n");
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  let finished = false;
  await page.route("**/api/v1/**", (route) => {
    const url = new URL(route.request().url());
    const path = url.pathname.slice("/api/v1/".length);
    if (path !== "chats/7/events")
      return route.fulfill({
        json: responses[path] ?? {},
        status: path in responses ? 200 : 404,
      });
    const after = Number(url.searchParams.get("after"));
    const events = [
      { id: 1, kind: "user", body: "Check *build*" },
      { id: 2, kind: "command", body: "echo **literal**" },
      { id: 3, kind: "delta", body: "**Run" },
      { id: 4, kind: "delta", body: "ning**" },
      ...(finished ? [{ id: 5, kind: "assistant", body: source }] : []),
    ];
    return route.fulfill({
      json: {
        status: thread.status,
        pending: null,
        events: events
          .filter((e) => e.id > after)
          .map((e) => ({ ...e, created: 1 })),
      },
    });
  });
  await page.goto("/#chat/7");
  const reply = page.locator("article:not(.mine) .markdown");
  await expect(page.locator(".mine em")).toHaveText("build");
  await expect(page.locator(".transcript details pre")).toHaveText(
    "echo **literal**",
  );
  await expect(reply.locator("strong")).toHaveText("Running");
  finished = true;
  thread.status = "completed";
  await expect(reply.getByRole("heading", { name: "Results" })).toBeVisible();
  await page.reload();
  await expect(reply.locator("strong")).toHaveText("Passed");
  await expect(reply.locator("li li")).toHaveText("Nested");
  await expect(reply.getByRole("checkbox")).toBeChecked();
  await expect(reply.locator("p code")).toHaveText("npm test");
  await expect(reply.locator("blockquote")).toHaveText("All checks passed");
  await expect(reply.locator("pre code.language-ts")).toContainText("<tag>");
  await expect(reply.locator(".language-ts .hljs-keyword")).toHaveText("const");
  await expect(reply.locator(".language-unknown-language span")).toHaveCount(0);
  await expect(reply.getByRole("cell", { name: "Build" })).toBeAttached();
  await expect(reply.locator("img,script")).toHaveCount(0);
  await expect(reply.locator("a")).toHaveCount(1);
  await expect(reply.locator("a")).toHaveAttribute(
    "href",
    "https://example.test/summary",
  );
  await page.evaluate(() => {
    navigator.clipboard.writeText = async (text) => {
      document.body.dataset.copied = text;
    };
  });
  await page
    .locator("article:not(.mine)")
    .getByRole("button", { name: "Copy message" })
    .click();
  expect(await page.locator("body").getAttribute("data-copied")).toBe(source);
  const copy = reply.getByRole("button", { name: "Copy code", exact: true });
  await expect(copy).toHaveCount(2);
  await copy.first().press("Enter");
  await expect(reply.getByText("Copied", { exact: true })).toBeVisible();
  expect(await page.locator("body").getAttribute("data-copied")).toBe(
    "const v = '<tag>'; // " + wide,
  );
  await copy.last().click();
  expect(await page.locator("body").getAttribute("data-copied")).toBe(
    "  some <literal> & text\nsecond line",
  );
  await page.evaluate(() => {
    navigator.clipboard.writeText = async () => {
      throw new Error("denied");
    };
  });
  await copy.first().click();
  await expect(reply.getByText("Copy failed")).toBeVisible();
  for (const [width, height] of [
    [1920, 1080],
    [1000, 680],
    [851, 580],
    [820, 640],
    [360, 740],
    [320, 640],
  ]) {
    await page.setViewportSize({ width, height });
    if (width === 820)
      await page.getByRole("button", { name: "Use dark theme" }).click();
    const box = await page.locator(".chat").boundingBox();
    expect(width - box!.x - box!.width).toBeGreaterThanOrEqual(7);
    expect(width - box!.x - box!.width).toBeLessThanOrEqual(17);
    expect(height - box!.y - box!.height).toBeLessThanOrEqual(17);
    expect(height - box!.y - box!.height).toBeGreaterThanOrEqual(7);
    await expect(
      page.getByRole("textbox", { name: "Message", exact: true }),
    ).toBeInViewport({ ratio: 1 });
    expect(
      await page
        .locator(".transcript")
        .evaluate((el) => el.scrollWidth - el.clientWidth),
    ).toBe(0);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBe(width);
    if (width === 360) {
      for (const selector of ["pre", ".table-scroll"])
        expect(
          await reply
            .locator(selector)
            .first()
            .evaluate((el) => el.scrollWidth > el.clientWidth),
        ).toBe(true);
    }
    await page.screenshot({
      path: test.info().outputPath("chat-" + width + ".png"),
    });
  }
  expect(errors).toEqual([]);
});
