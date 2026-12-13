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
  ["links", "/admin/links"],
  ["mail", "/admin/mail"],
  ["domains", "/admin/domains"],
];

const browser = await chromium.launch();
const page = await browser.newPage({
  viewport: { width: 1440, height: 900 },
  deviceScaleFactor: 2,
});

async function signIn() {
  await page.goto(`${base}/admin/`, { waitUntil: "networkidle" });
  if ((await page.locator('input[name="password"]').count()) === 0) return;
  await page.fill('input[name="email"]', user);
  await page.fill('input[name="password"]', password);
  const login = page.waitForResponse((res) => res.url().endsWith("/api/auth/login"), {
    timeout: 30000,
  });
  await page.locator('button[type="submit"]').click();
  const response = await login;
  if (!response.ok()) throw new Error(`sign-in failed: ${response.status()}`);
  await page.waitForLoadState("networkidle");
  if ((await page.locator('input[name="password"]').count()) > 0) {
    throw new Error("sign-in did not leave the sign-in form");
  }
}

await signIn();

for (const [name, route] of shots) {
  await page.goto(`${base}${route}`, { waitUntil: "networkidle" });
  await page.waitForTimeout(750);
  const target = path.join(root, "assets", `screenshot-${name}.png`);
  await page.screenshot({ path: target });
  console.log(target);
}

await browser.close();
