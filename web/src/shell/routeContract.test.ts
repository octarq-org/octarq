import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { registerUIPlugin, resetRegistry, type UIPlugin } from "@octarq/plugin-sdk";
import type { MenuItem } from "../api";
import { matchRegisteredRoute, normalizeRouteKey } from "./routeKeys";
import { auditRouteContract, resetRouteContractErrors, routeContractRuns } from "./routeContract";

function menu(overrides: Partial<MenuItem>): MenuItem {
  return {
    id: "menu",
    label: "Menu",
    path: "/overview",
    routeKey: "/overview",
    icon: "layout-dashboard",
    category: "Workspace",
    ...overrides,
  };
}

function pluginWith(name: string, path: string): UIPlugin {
  return { name, routes: [{ path, Component: () => null }] } as unknown as UIPlugin;
}

beforeEach(() => {
  resetRegistry();
  resetRouteContractErrors();
});

afterEach(() => {
  resetRegistry();
  resetRouteContractErrors();
});

describe("normalizeRouteKey", () => {
  it("drops the query and hash", () => {
    expect(normalizeRouteKey("/data?create=1")).toBe("/data");
    expect(normalizeRouteKey("/settings/security#sessions")).toBe("/settings/security");
  });

  it("trims trailing slashes but keeps the root", () => {
    expect(normalizeRouteKey("/settings/")).toBe("/settings");
    expect(normalizeRouteKey("/links///")).toBe("/links");
    expect(normalizeRouteKey("/")).toBe("/");
  });

  it("adds a leading slash and preserves case", () => {
    expect(normalizeRouteKey("overview")).toBe("/overview");
    expect(normalizeRouteKey("/Settings/General")).toBe("/Settings/General");
  });
});

describe("matchRegisteredRoute", () => {
  it("matches a static shell route matched through a query and trailing slash", () => {
    expect(matchRegisteredRoute("/overview/?create=1")).toBe("/overview");
  });

  it("matches dynamic segments and their parent pages for documented routes", () => {
    expect(matchRegisteredRoute("/data/customers")).toBe("/data/:slug");
    expect(matchRegisteredRoute("/data/customers/extra")).toBe("/data/:slug");
    expect(matchRegisteredRoute("/data")).toBe("/data/:slug");
  });

  it("requires an exact match for a menu key", () => {
    expect(matchRegisteredRoute("/data/customers", undefined, "exact")).toBe("/data/:slug");
    expect(matchRegisteredRoute("/overview/nope", undefined, "exact")).toBeUndefined();
    expect(matchRegisteredRoute("/data", undefined, "exact")).toBeUndefined();
  });

  it("matches a concrete child and the bare parent, not an unknown child", () => {
    expect(matchRegisteredRoute("/settings/general")).toBe("/settings/general");
    expect(matchRegisteredRoute("/settings")).toBe("/settings");
    expect(matchRegisteredRoute("/notifications")).toBe("/notifications");
    expect(matchRegisteredRoute("/settings/ghost")).toBeUndefined();
  });

  it("returns undefined for an unknown path", () => {
    expect(matchRegisteredRoute("/not-a-page")).toBeUndefined();
  });
});

describe("auditRouteContract", () => {
  it("accepts menus whose routeKey normalizes to a registered route", () => {
    const errors = auditRouteContract({
      menus: [menu({ id: "overview", path: "/overview/?create=1", routeKey: "/overview/" })],
    });
    expect(errors).toEqual([]);
  });

  it("reports a menu whose routeKey matches no registered route", () => {
    const errors = auditRouteContract({
      menus: [menu({ id: "ghost", path: "/ghost", routeKey: "/ghost" })],
    });
    expect(errors).toHaveLength(1);
    expect(errors[0]).toContain('menu "ghost"');
    expect(errors[0]).toContain("/ghost");
  });

  it("reports a menu with an empty routeKey", () => {
    const errors = auditRouteContract({
      menus: [menu({ id: "empty", path: "/overview", routeKey: "" })],
    });
    expect(errors).toHaveLength(1);
    expect(errors[0]).toContain("empty routeKey");
  });

  it("ignores external menus", () => {
    const errors = auditRouteContract({
      menus: [menu({ id: "desk", path: "https://example.com/desk", routeKey: "", external: true })],
    });
    expect(errors).toEqual([]);
  });

  it("allows two menus to share a routeKey", () => {
    const errors = auditRouteContract({
      menus: [
        menu({ id: "overview", path: "/overview", routeKey: "/overview" }),
        menu({ id: "overview-new", path: "/overview?create=1", routeKey: "/overview" }),
      ],
    });
    expect(errors).toEqual([]);
  });

  it("reports a help doc whose routeKey has no registered route", () => {
    const errors = auditRouteContract({
      docs: [{ slug: "ghost-doc", routeKeys: ["/ghost-page"] }],
    });
    expect(errors).toHaveLength(1);
    expect(errors[0]).toContain('help doc "ghost-doc"');
  });

  it("reports two help docs claiming the same routeKey", () => {
    const errors = auditRouteContract({
      docs: [
        { slug: "first", routeKeys: ["/overview"] },
        { slug: "second", routeKeys: ["/overview/"] },
      ],
    });
    expect(errors).toHaveLength(1);
    expect(errors[0]).toContain('"first"');
    expect(errors[0]).toContain('"second"');
  });

  it("reports two UI routes registered with the same normalized pattern", () => {
    registerUIPlugin(pluginWith("first-plugin", "/dup-route"));
    registerUIPlugin(pluginWith("second-plugin", "/dup-route/"));
    const errors = auditRouteContract({ menus: [] });
    expect(errors).toHaveLength(1);
    expect(errors[0]).toContain('"/dup-route"');
    expect(errors[0]).toContain("more than once");
  });
});

describe("auditRouteContract", () => {
  it("rejects a menu key that only matches a parent route", () => {
    const errors = auditRouteContract({ menus: [menu({ routeKey: "/overview/nope" })] });
    expect(errors).toContain('menu "menu" routeKey "/overview/nope" matches no registered route');
  });

  it("counts each audit it runs", () => {
    auditRouteContract({ menus: [menu({})] });
    auditRouteContract({ docs: [{ slug: "quickstart", routeKeys: ["/overview"] }] });
    expect(routeContractRuns.menus).toBe(1);
    expect(routeContractRuns.docs).toBe(1);
  });
});
