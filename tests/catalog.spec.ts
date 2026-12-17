import { readFileSync } from "node:fs";
import { test, expect } from "@playwright/test";

test("save, reopen and forget a directory on desktop and mobile", async ({
  page,
}) => {
  test.setTimeout(60000);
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
  await page.getByRole("button", { name: "Create owner account" }).click();
  await expect(page.getByText("No workspaces yet")).toBeVisible();
  await page.getByRole("button", { name: "Clone repository" }).click();
  const clone = page.getByRole("dialog");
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
  await page.getByRole("button", { name: "Use dark theme" }).click();
  await page.setViewportSize({ width: 360, height: 740 });
  await page.reload();
  await expect(
    page.getByRole("button", { name: "Use light theme" }),
  ).toBeVisible();
  await expect(page.getByText("Claude Code", { exact: true })).toBeVisible();
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(360);
  await page.getByRole("button", { name: /^Forget / }).click();
  await modal.getByRole("button", { name: "Forget" }).click();
  await expect(page.getByText("No workspaces yet")).toBeVisible();
  await page.getByRole("link", { name: "Agents", exact: true }).click();
  await expect(page.getByText("OpenAI Codex")).toBeVisible();
  await expect(page.getByText("Claude Code", { exact: true })).toBeVisible();

  await page.getByRole("link", { name: "Users" }).click();
  await page.getByLabel("Username").fill("reader");
  await page.getByLabel("New password").fill("temporary-test-reader");
  await page.getByRole("button", { name: "Add viewer" }).click();
  await page.getByRole("button", { name: "Disable reader" }).click();
  await expect(page.getByText("Disabled")).toBeVisible();
  await page.getByRole("link", { name: "Workspaces", exact: true }).click();
  await page.getByRole("button", { name: "Add workspace" }).click();
  await modal.locator("input").fill(process.cwd() + "/web");
  await modal.getByRole("button", { name: "Add workspace" }).click();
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
  let started = false,
    approved = false;
  await page.route("**/api/v1/chats", async (route) => {
    if (route.request().method() === "POST") {
      const data = route.request().postDataJSON();
      expect(data).toMatchObject({
        model: "test",
        effort: "high",
        message: "Run\ntests",
      });
      started = true;
      return route.fulfill({ status: 202, json: { id: 5 } });
    }
    return route.fulfill({
      json: started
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
  await page.getByRole("link", { name: /^Chat in/ }).click();
  const input = page.getByLabel("Message", { exact: true });
  await input.fill("Run");
  await input.press("Shift+Enter");
  await input.pressSequentially("tests");
  await expect(input).toHaveValue("Run\ntests");
  await expect(page.getByRole("combobox", { name: "Model" })).toHaveCount(0);
  await page.getByRole("button", { name: "Sign in with ChatGPT" }).click();
  await expect(page.getByText("Open OpenAI sign-in")).toBeVisible();
  await expect(page.getByRole("button", { name: /^Model -/ })).toBeVisible({
    timeout: 10000,
  });
  await expect(input).toHaveValue("Run\ntests");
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
  await input.press("Enter");
  await expect(page.getByText("Waiting for you")).toBeVisible();
  await page.reload();
  await page.getByRole("button", { name: "Allow once" }).click();
  await expect(page.getByText("Tests passed")).toBeVisible();
  await expect(page.locator("article")).toHaveCount(2);
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(360);
  await page.screenshot({ path: test.info().outputPath("mobile.png") });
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
  await page.getByRole("link", { name: "Workspaces", exact: true }).click();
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
