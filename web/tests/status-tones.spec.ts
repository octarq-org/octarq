import { test, expect } from "@playwright/test";
import { ADMIN_USER, ADMIN_PASSWORD, signIn } from "./helpers";

test.describe("semantic status tones", () => {
  test("renders status badges through the semantic token vocabulary", async ({ page }) => {
    await signIn(page, ADMIN_USER, ADMIN_PASSWORD);
    await expect(page.getByRole("button", { name: "Settings" })).toBeVisible();

    await page.goto("/admin/settings/plugins");
    await expect(page.getByText(/^●?\s*Built-in$/).first()).toBeVisible({ timeout: 15000 });
    await expect(page.getByText(/^●?\s*Built-in$/).first()).toHaveClass(/bg-review-bg/);
    await expect(page.getByText(/^●?\s*Always on$/).first()).toHaveClass(/bg-review-bg/);
    await page.screenshot({ path: "test-results/tone-plugins.png", fullPage: true });

    await page.goto("/admin/settings/members");
    await page.getByPlaceholder("colleague@example.com").fill("pending-tone@example.com");
    await page.getByRole("button", { name: /Invite Member/i }).click();
    await page.reload();
    await expect(page.getByText(/^●?\s*Pending$/).first()).toBeVisible({ timeout: 15000 });
    await expect(page.getByText(/^●?\s*Pending$/).first()).toHaveClass(/bg-warning-bg/);
    await page.screenshot({ path: "test-results/tone-members.png", fullPage: true });

    await page.goto("/admin/settings/security");
    await expect(page.getByText(/^●?\s*Current$/).first()).toBeVisible({ timeout: 15000 });
    await expect(page.getByText(/^●?\s*Current$/).first()).toHaveClass(/bg-success-bg/);
    await expect(page.getByText(/^●?\s*Disabled$/).first()).toHaveClass(/bg-muted\/70/);
    await page.screenshot({ path: "test-results/tone-security.png", fullPage: true });

    await page.goto("/instance");
    await expect(page.getByText("Instance console").first()).toBeVisible({ timeout: 15000 });
    await expect(page.getByText(/^●?\s*Blocked$/).first()).toHaveClass(/bg-danger-bg/);
    await expect(page.getByText(/^●?\s*Done$/).first()).toHaveClass(/bg-success-bg/);
    await page.screenshot({ path: "test-results/tone-instance.png", fullPage: true });
  });
});
