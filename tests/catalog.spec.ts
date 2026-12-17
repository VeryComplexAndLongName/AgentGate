import { test, expect } from "@playwright/test";

test("save, reopen and forget a directory on desktop and mobile", async ({
  page,
}) => {
  await page.goto("/");
  await expect(page.getByText("No workspaces yet")).toBeVisible();
  await page.getByRole("button", { name: "Add workspace" }).click();
  const modal = page.getByRole("dialog");
  await modal.getByRole("textbox").fill("invalid");
  await modal.getByRole("button", { name: "Add workspace" }).click();
  await expect(modal.getByRole("alert")).toBeVisible();
  await modal.getByRole("textbox").fill(process.cwd());
  await modal.getByRole("combobox").selectOption("claude");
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
  await expect(page.getByText("Claude Code")).toBeVisible();
});
