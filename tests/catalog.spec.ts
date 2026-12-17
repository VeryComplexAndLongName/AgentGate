import { readFileSync } from "node:fs";
import { test, expect } from "@playwright/test";

test("save, reopen and forget a directory on desktop and mobile", async ({
  page,
}) => {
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
  await page.route("**/api/v1/codex", (route) =>
    route.fulfill({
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
        message: "Run tests",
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
  await page.getByLabel("Reasoning effort").selectOption("high");
  await page.getByLabel("Message", { exact: true }).fill("Run tests");
  await page.getByRole("button", { name: "Send message" }).click();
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
});
