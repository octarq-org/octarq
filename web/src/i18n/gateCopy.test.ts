import { describe, expect, it } from "vitest";
import { uiCommon } from "./pages/uiCommon";

const LOCALES = ["en", "zh", "es", "pt", "ja"] as const;
const RAW_HTTP_STATUS = /\b(?:400|401|402|403|404|500|502|503)\b/;

const GATE_KEYS = [
  "lockedIntro",
  "upgradeTo",
  "accessDeniedTitle",
  "accessDeniedBody",
  "accessDeniedLink",
  "routeUnavailableTitle",
  "routeUnavailableBody",
  "pluginDisabledTitle",
  "pluginDisabledBody",
  "pluginDisabledAdminBody",
  "pluginDisabledAdminLink",
] as const;

describe("route gate copy", () => {
  it("defines every canonical gate string in all five locales", () => {
    for (const locale of LOCALES) {
      const dict = uiCommon[locale] as Record<string, string>;
      for (const key of GATE_KEYS) {
        expect(dict[key], `uiCommon.${locale}.${key}`).toBeTruthy();
      }
    }
  });

  it("never exposes a raw HTTP status code in any locale", () => {
    for (const locale of LOCALES) {
      const dict = uiCommon[locale] as Record<string, string>;
      for (const key of GATE_KEYS) {
        expect(dict[key], `uiCommon.${locale}.${key}`).not.toMatch(RAW_HTTP_STATUS);
      }
    }
  });

  it("keeps the English gate copy in ASD-STE100 shape", () => {
    const en = uiCommon.en as Record<string, string>;
    for (const key of GATE_KEYS) {
      const text = en[key];
      expect(text, `uiCommon.en.${key}`).not.toContain("!");
      for (const sentence of text.split(/(?<=[.!?])\s+/).filter(Boolean)) {
        const words = sentence.split(" ").filter(Boolean);
        expect(words.length, `${key}: ${sentence}`).toBeLessThanOrEqual(20);
      }
    }
  });

  it("keeps the unavailable state free of any upgrade wording", () => {
    const en = uiCommon.en as Record<string, string>;
    expect(en.routeUnavailableTitle).not.toMatch(/upgrade/i);
    expect(en.routeUnavailableBody).not.toMatch(/upgrade/i);
  });
});
