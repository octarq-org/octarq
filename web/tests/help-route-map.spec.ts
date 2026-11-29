import { test, expect } from "@playwright/test";
import { ADMIN_USER, ADMIN_PASSWORD, signIn } from "./helpers";

interface HelpDoc {
  slug: string;
  title: string;
  routes?: string[];
}

test.describe("help route map", () => {
  test("every documented route has exactly one owner", async ({ page }) => {
    await signIn(page, ADMIN_USER, ADMIN_PASSWORD);
    await expect(page.getByRole("button", { name: "Settings" })).toBeVisible();

    const response = await page.request.get("/api/help/docs");
    expect(response.ok()).toBeTruthy();
    const docs = (await response.json()) as HelpDoc[];

    const routed = docs.filter((doc) => (doc.routes ?? []).length > 0);
    expect(routed.length).toBeGreaterThan(0);

    const owner = new Map<string, string>();
    for (const doc of routed) {
      for (const raw of doc.routes ?? []) {
        const route = raw.trim().replace(/\/+$/, "");
        expect(route.startsWith("/"), `${doc.slug}: help route must start with /`).toBeTruthy();
        expect(route, `${doc.slug}: help route must not carry a query or hash`).not.toMatch(/[?#]/);

        const previous = owner.get(route);
        expect(
          previous ?? doc.slug,
          `${route} is claimed by both ${previous} and ${doc.slug}`,
        ).toBe(doc.slug);
        owner.set(route, doc.slug);
      }
    }
  });
});
