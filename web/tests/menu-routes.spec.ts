import { test, expect } from "@playwright/test";
import { ADMIN_USER, ADMIN_PASSWORD, signIn } from "./helpers";

interface MenuEntry {
  id: string;
  label: string;
  path: string;
  external: boolean;
}

test.describe("menu and route consistency", () => {
  test("every menu entry opens a rendered page", async ({ page }) => {
    await signIn(page, ADMIN_USER, ADMIN_PASSWORD);
    await expect(page.getByRole("button", { name: "Settings" })).toBeVisible();

    const response = await page.request.get("/api/menus");
    expect(response.ok()).toBeTruthy();
    const menus = (await response.json()) as MenuEntry[];
    expect(menus.length).toBeGreaterThan(0);

    expect(new Set(menus.map((m) => m.id)).size).toBe(menus.length);
    expect(new Set(menus.map((m) => m.path)).size).toBe(menus.length);

    for (const menu of menus.filter((m) => !m.external)) {
      await page.goto(`/admin${menu.path}`);
      await page.waitForLoadState("networkidle");
      await expect(page.getByText("Not part of this build")).toHaveCount(0);
      await expect(page.getByText("This page is not available.")).toHaveCount(0);
      await expect(page.locator("#main-content")).not.toBeEmpty();
      await expect(page.getByRole("button", { name: "Settings" })).toBeVisible();
    }
  });

  test("every instance menu entry opens a rendered page", async ({ page }) => {
    await signIn(page, ADMIN_USER, ADMIN_PASSWORD);
    await expect(page.getByRole("button", { name: "Settings" })).toBeVisible();

    const response = await page.request.get("/api/instance/menus");
    expect(response.ok()).toBeTruthy();
    const menus = (await response.json()) as MenuEntry[];

    expect(new Set(menus.map((m) => m.id)).size).toBe(menus.length);

    for (const menu of menus.filter((m) => !m.external)) {
      await page.goto(`/instance${menu.path}`);
      await page.waitForLoadState("networkidle");
      await expect(page.getByText("Not part of this build")).toHaveCount(0);
      await expect(page.locator("main")).not.toBeEmpty();
    }
  });
});
