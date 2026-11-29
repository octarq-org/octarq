import { test, expect } from "@playwright/test";
import { ADMIN_USER, ADMIN_PASSWORD, signIn } from "./helpers";

test.describe("route contract", () => {
  test("menus and help docs match the registered routes", async ({ page }) => {
    await signIn(page, ADMIN_USER, ADMIN_PASSWORD);
    await expect(page.getByRole("button", { name: "Settings" })).toBeVisible();

    await page.goto("/admin/overview");
    await page.waitForLoadState("networkidle");

    await page.goto("/admin/settings/plugins");
    await page.waitForLoadState("networkidle");
    await expect(page.getByRole("button", { name: "Settings" })).toBeVisible();
    await page.getByRole("button", { name: "Open help" }).click();
    await expect(page.getByTestId("help-drawer")).toBeVisible();

    const runs = await page.evaluate("window.__octarqRouteContractRuns");
    expect(runs.menus).toBeGreaterThan(0);
    expect(runs.docs).toBeGreaterThan(0);

    const instanceMenus = await page.request.get("/api/instance/menus");
    expect(instanceMenus.ok()).toBeTruthy();
    const instanceErrors = await page.evaluate(
      (menus) => window.__octarqAuditInstanceMenus(menus),
      await instanceMenus.json(),
    );
    expect(instanceErrors).toEqual([]);

    const errors = await page.evaluate("window.__octarqRouteContractErrors");
    expect(errors).toEqual([]);
  });
});
