import path from "node:path";
import { createRequire } from "node:module";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const require = createRequire(path.join(root, "web/package.json"));
const { chromium } = require("@playwright/test");

const base = (process.env.OCTARQ_DEMO_URL || "http://localhost:18080").replace(/\/$/, "");
const user = process.env.OCTARQ_DEMO_USER || "admin";
const password = process.env.OCTARQ_DEMO_PASSWORD || "octarq-demo-admin";

const shots = [
  ["overview", "/admin/"],
  ["links", "/links"],
  ["mail", "/mail"],
  ["domains", "/domains"],
];

const browser = await chromium.launch();
const page = await browser.newPage({
  viewport: { width: 1440, height: 900 },
  deviceScaleFactor: 2,
});

await page.goto(`${base}/admin/`, { waitUntil: "networkidle" });
if (await page.locator('input[name="password"]').count()) {
  await page.fill('input[name="email"]', user);
  await page.fill('input[name="password"]', password);
  await page.locator('button[type="submit"]').click();
  await page.waitForLoadState("networkidle");
}

for (const [name, route] of shots) {
  await page.goto(`${base}${route}`, { waitUntil: "networkidle" });
  await page.waitForTimeout(750);
  const target = path.join(root, "assets", `screenshot-${name}.png`);
  await page.screenshot({ path: target });
  console.log(target);
}

await browser.close();
