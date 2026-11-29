import { test, expect } from "@playwright/test";
import { ADMIN_USER, ADMIN_PASSWORD, signIn } from "./helpers";

test.describe("plugin UI contract", () => {
  test("every registered static route renders a page", async ({ page }) => {
    await signIn(page, ADMIN_USER, ADMIN_PASSWORD);
    await expect(page.getByRole("button", { name: "Settings" })).toBeVisible();

    const patterns = (await page.evaluate("window.__octarqOpenableRoutes()")) as string[];
    expect(patterns.length).toBeGreaterThan(0);

    for (const pattern of patterns) {
      const url = pattern.startsWith("/admin/") ? pattern : `/admin${pattern}`;
      await page.goto(url);
      await page.waitForLoadState("networkidle");
      await expect(page.getByText("Not part of this build")).toHaveCount(0);
      await expect(page.getByText("This page is not available.")).toHaveCount(0);
      await expect(page.locator("main")).not.toBeEmpty();
    }
  });
});
