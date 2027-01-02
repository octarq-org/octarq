import { describe, it, expect } from "vitest";
import type { UIArea } from "@octarq/plugin-sdk";
import { NavigationTree, BUILTIN_AREA_GROUPS } from "./NavigationTree";
import { MenuItem, PluginInfo } from "../api";
import { FOOTER_PLACEMENT } from "./areas";

const COMMERCE_AREA: UIArea = {
  id: "commerce",
  title: "Commerce",
  subtitle: "Revenue and billing",
  icon: "wallet",
  groups: ["Sales", "Finance"],
};

describe("NavigationTree domain model", () => {
  describe("NavigationTree.resolveCategoryToArea", () => {
    it("matches special placement keywords", () => {
      expect(NavigationTree.resolveCategoryToArea("footer")).toBe(FOOTER_PLACEMENT);
      expect(NavigationTree.resolveCategoryToArea("resources")).toBe(FOOTER_PLACEMENT);
      expect(NavigationTree.resolveCategoryToArea("settings")).toBe("settings");
      expect(NavigationTree.resolveCategoryToArea("instance")).toBe("settings");
      expect(NavigationTree.resolveCategoryToArea("account")).toBe("settings");
      expect(NavigationTree.resolveCategoryToArea("personal")).toBe("personal");
      expect(NavigationTree.resolveCategoryToArea("integrations")).toBe("settings");
    });

    it("matches plugin-declared areas by id or declared group label", () => {
      expect(NavigationTree.resolveCategoryToArea("commerce", [COMMERCE_AREA])).toBe("commerce");
      expect(NavigationTree.resolveCategoryToArea("COMMERCE", [COMMERCE_AREA])).toBe("commerce");
      expect(NavigationTree.resolveCategoryToArea("Sales", [COMMERCE_AREA])).toBe("commerce");
      expect(NavigationTree.resolveCategoryToArea("finance", [COMMERCE_AREA])).toBe("commerce");
    });

    it("does NOT match plugin area by title", () => {
      const custom: UIArea = { ...COMMERCE_AREA, title: "Storefront" };
      expect(NavigationTree.resolveCategoryToArea("Storefront", [custom])).not.toBe("commerce");
    });

    it("matches built-in areas deterministically by id and routes plugin groups by declaration", () => {
      expect(NavigationTree.resolveCategoryToArea("assets")).toBe("assets");
      expect(NavigationTree.resolveCategoryToArea("infrastructure")).toBe("assets");
      expect(NavigationTree.resolveCategoryToArea("operations")).toBe("operations");

      const shipped: UIArea = { id: "assets", title: "Infrastructure", groups: ["Network", "Hosting"] };
      expect(NavigationTree.resolveCategoryToArea("Network", [shipped])).toBe("assets");
      expect(NavigationTree.resolveCategoryToArea("hosting", [shipped])).toBe("assets");
      expect(NavigationTree.resolveCategoryToArea("Storage & Databases", [shipped])).toBe("operations");

      expect(NavigationTree.resolveCategoryToArea("Workspace")).toBe("operations");
      expect(NavigationTree.resolveCategoryToArea("Marketing")).toBe("operations");
    });

    it("eliminates keyword fuzzy substring heuristics and plugin category hardcoding", () => {
      expect(NavigationTree.resolveCategoryToArea("storage")).toBe("operations");
      expect(NavigationTree.resolveCategoryToArea("databases")).toBe("operations");
      expect(NavigationTree.resolveCategoryToArea("asset-tracking")).toBe("operations");
      expect(NavigationTree.resolveCategoryToArea("cloud-compute-hub")).toBe("operations");
      expect(NavigationTree.resolveCategoryToArea("infra_nodes")).toBe("operations");
      expect(NavigationTree.resolveCategoryToArea("security-audit-tool")).toBe("operations");
      expect(NavigationTree.resolveCategoryToArea("unknown-category")).toBe("operations");
      expect(NavigationTree.resolveCategoryToArea(undefined)).toBe("operations");
    });
  });

  describe("NavigationTree.resolveMenuToArea", () => {
    it("prioritizes explicit area metadata over category fallback", () => {
      expect(
        NavigationTree.resolveMenuToArea({
          id: "s3",
          label: "Storage",
          path: "/storage", routeKey: "/storage",
          icon: "hard-drive",
          category: "storage",
          area: "assets",
        }),
      ).toBe("assets");

      expect(
        NavigationTree.resolveMenuToArea({
          id: "pg",
          label: "Databases",
          path: "/databases", routeKey: "/databases",
          icon: "database",
          category: "databases",
          area: "assets",
        }),
      ).toBe("assets");

      expect(
        NavigationTree.resolveMenuToArea({
          id: "custom",
          label: "Custom Tool",
          path: "/custom", routeKey: "/custom",
          icon: "puzzle",
          category: "operations",
          area: "assets",
        }),
      ).toBe("assets");

      expect(
        NavigationTree.resolveMenuToArea({
          id: "links",
          label: "Links",
          path: "/links", routeKey: "/links",
          icon: "link-2",
          category: "Marketing",
          area: "operations",
        }),
      ).toBe("operations");

      expect(
        NavigationTree.resolveMenuToArea({
          id: "custom-settings",
          label: "Custom Settings",
          path: "/settings/custom", routeKey: "/settings/custom",
          icon: "settings",
          category: "Custom",
          area: "settings",
        }),
      ).toBe("settings");
    });

    it("respects plugin-declared UIArea via area metadata", () => {
      expect(
        NavigationTree.resolveMenuToArea(
          {
            id: "billing",
            label: "Billing",
            path: "/billing", routeKey: "/billing",
            icon: "wallet",
            category: "billing",
            area: "commerce",
          },
          [COMMERCE_AREA],
        ),
      ).toBe("commerce");
    });

    it("falls back to category resolution when area metadata is omitted", () => {
      const assetsArea: UIArea = { id: "assets", title: "Infrastructure", groups: ["Network"] };
      expect(
        NavigationTree.resolveMenuToArea(
          {
            id: "domains",
            label: "DNS",
            path: "/domains", routeKey: "/domains",
            icon: "globe",
            category: "Network",
          },
          [assetsArea],
        ),
      ).toBe("assets");

      expect(
        NavigationTree.resolveMenuToArea({
          id: "domains",
          label: "DNS",
          path: "/domains", routeKey: "/domains",
          icon: "globe",
          category: "Network",
        }),
      ).toBe("operations");

      expect(
        NavigationTree.resolveMenuToArea({
          id: "overview",
          label: "Overview",
          path: "/overview", routeKey: "/overview",
          icon: "layout-dashboard",
          category: "Workspace",
        }),
      ).toBe("operations");

      expect(
        NavigationTree.resolveMenuToArea({
          id: "unclaimed",
          label: "Unclaimed",
          path: "/unclaimed", routeKey: "/unclaimed",
          icon: "puzzle",
          category: "storage",
        }),
      ).toBe("operations");
    });

    it("routes footer placement accurately", () => {
      expect(
        NavigationTree.resolveMenuToArea({
          id: "help",
          label: "Help",
          path: "/help", routeKey: "/help",
          icon: "book",
          category: "footer",
        }),
      ).toBe(FOOTER_PLACEMENT);

      expect(
        NavigationTree.resolveMenuToArea({
          id: "docs",
          label: "Docs",
          path: "/docs", routeKey: "/docs",
          icon: "book-open",
          category: "resources",
        }),
      ).toBe(FOOTER_PLACEMENT);

      expect(
        NavigationTree.resolveMenuToArea({
          id: "extra-footer",
          label: "Extra",
          path: "/extra", routeKey: "/extra",
          icon: "book",
          category: "documentation",
          area: "footer",
        }),
      ).toBe(FOOTER_PLACEMENT);
    });
  });

  describe("NavigationTree.build", () => {
    it("assembles menus into appropriate areas and drops empty areas", () => {
      const menus: MenuItem[] = [
        { id: "overview", label: "Overview", path: "/overview", routeKey: "/overview", icon: "layout-dashboard", category: "Workspace" },
        { id: "links", label: "Links", path: "/links", routeKey: "/links", icon: "link-2", category: "Marketing" },
        { id: "domains", label: "DNS", path: "/domains", routeKey: "/domains", icon: "globe", category: "Network", area: "assets" },
        { id: "help", label: "Help", path: "/help", routeKey: "/help", icon: "book", category: "footer" },
      ];

      const tree = NavigationTree.build({
        menus,
        plugins: [],
        pluginAreas: [],
        backendLoaded: true,
      });

      const areaIds = tree.areas.map((a) => a.id);
      expect(areaIds).toContain("operations");
      expect(areaIds).toContain("assets");

      const ops = tree.findArea("operations")!;
      expect(ops).toBeDefined();
      const opsGroupLabels = ops.groups.map((g) => g.label);
      expect(opsGroupLabels).toContain("Workspace");
      expect(opsGroupLabels).toContain("Marketing");

      const assets = tree.findArea("assets")!;
      expect(assets).toBeDefined();
      const assetsGroupLabels = assets.groups.map((g) => g.label);
      expect(assetsGroupLabels).toContain("Network");

      expect(tree.footerItems.some((f) => f.id === "help")).toBe(true);
    });

    it("carries a plugin's external flag into the nav item", () => {
      const menus: MenuItem[] = [
        { id: "overview", label: "Overview", path: "/overview", routeKey: "/overview", icon: "layout-dashboard", category: "Workspace" },
        { id: "desk", label: "Desk", path: "/desk", routeKey: "/desk", icon: "bot", category: "Workspace", external: true },
      ];

      const tree = NavigationTree.build({ menus, plugins: [], backendLoaded: true });
      const items = tree.findArea("operations")!.groups.flatMap((g) => g.items);

      expect(items.find((i) => i.id === "desk")?.external).toBe(true);
      expect(items.find((i) => i.id === "overview")?.external).toBeUndefined();
    });

    it("drops empty areas when no menus are present for them", () => {
      const menus: MenuItem[] = [
        { id: "overview", label: "Overview", path: "/overview", routeKey: "/overview", icon: "layout-dashboard", category: "Workspace" },
      ];

      const tree = NavigationTree.build({
        menus,
        plugins: [],
        pluginAreas: [COMMERCE_AREA],
        backendLoaded: true,
      });

      const areaIds = tree.areas.map((a) => a.id);
      expect(areaIds).toContain("operations");
      expect(areaIds).not.toContain("assets");
      expect(areaIds).not.toContain("commerce");
    });

    it("routes personal menus to the Personal area and hides it when empty", () => {
      const menus: MenuItem[] = [
        { id: "pt", label: "PT Accounts", path: "/personal/pt", routeKey: "/personal/pt", icon: "hard-drive", category: "Accounts", area: "personal" },
        { id: "personal-twofa", label: "Personal 2FA", path: "/personal/twofa", routeKey: "/personal/twofa", icon: "shield", category: "Security", area: "personal" },
      ];

      const tree = NavigationTree.build({ menus, backendLoaded: true });
      const personal = tree.findArea("personal");
      expect(personal).toBeDefined();
      expect(personal!.groups.flatMap((g) => g.items.map((i) => i.id))).toEqual(["pt", "personal-twofa"]);
      expect(tree.settingsArea.groups.flatMap((g) => g.items.map((i) => i.id))).not.toContain("pt");

      const empty = NavigationTree.build({ menus: [], backendLoaded: true });
      expect(empty.areas.map((a) => a.id)).not.toContain("personal");
    });

    it("keeps the Personal area by default (showPersonalArea true)", () => {
      const menus: MenuItem[] = [
        { id: "pt", label: "PT Accounts", path: "/personal/pt", routeKey: "/personal/pt", icon: "hard-drive", category: "Accounts", area: "personal" },
      ];

      const tree = NavigationTree.build({ menus, backendLoaded: true, showPersonalArea: true });
      expect(tree.findArea("personal")).toBeDefined();
      expect(tree.findArea("personal")!.groups.flatMap((g) => g.items.map((i) => i.id))).toEqual(["pt"]);
      expect(tree.areas.map((a) => a.id)).toContain("personal");
    });

    it("drops Personal menus and the area when showPersonalArea is false", () => {
      const menus: MenuItem[] = [
        { id: "overview", label: "Overview", path: "/overview", routeKey: "/overview", icon: "layout-dashboard", category: "Workspace" },
        { id: "pt", label: "PT Accounts", path: "/personal/pt", routeKey: "/personal/pt", icon: "hard-drive", category: "Accounts", area: "personal" },
        { id: "personal-twofa", label: "Personal 2FA", path: "/personal/twofa", routeKey: "/personal/twofa", icon: "shield", category: "Security", area: "personal" },
        { id: "links", label: "Links", path: "/links", routeKey: "/links", icon: "link-2", category: "Marketing" },
      ];

      const tree = NavigationTree.build({ menus, backendLoaded: true, showPersonalArea: false });

      expect(tree.findArea("personal")).toBeUndefined();
      expect(tree.areas.map((a) => a.id)).not.toContain("personal");

      const allItems = tree.allAreas.flatMap((a) => a.groups.flatMap((g) => g.items.map((i) => i.id)));
      expect(allItems).not.toContain("pt");
      expect(allItems).not.toContain("personal-twofa");
      expect(allItems).toContain("overview");
      expect(allItems).toContain("links");

      expect(tree.isSettingsPath("/settings/appearance")).toBe(true);
      expect(tree.settingsArea.groups.flatMap((g) => g.items.map((i) => i.id))).toContain("appearance");
    });

    it("enforces declared group order within areas", () => {
      const pluginArea: UIArea = {
        id: "operations",
        title: "Operations",
        groups: ["Workspace", "Security", "System"],
      };
      const menus: MenuItem[] = [
        { id: "security-audit", label: "Security audit", path: "/security/audit", routeKey: "/security/audit", icon: "scroll-text", category: "Security" },
        { id: "audit", label: "Audit", path: "/audit", routeKey: "/audit", icon: "scroll-text", category: "System" },
        { id: "overview", label: "Overview", path: "/overview", routeKey: "/overview", icon: "layout-dashboard", category: "Workspace" },
      ];

      const tree = NavigationTree.build({
        menus,
        plugins: [],
        pluginAreas: [pluginArea],
        backendLoaded: true,
      });

      const ops = tree.findArea("operations")!;
      const groupLabels = ops.groups.map((g) => g.label);
      expect(groupLabels.indexOf("Workspace")).toBeLessThan(groupLabels.indexOf("Security"));
      expect(groupLabels.indexOf("Security")).toBeLessThan(groupLabels.indexOf("System"));

      expect(BUILTIN_AREA_GROUPS).toEqual({
        operations: ["Workspace", "Growth & Audience", "Communication", "AI"],
        assets: ["Hosting", "Network", "Storage & Databases"],
        governance: ["Access", "Compliance"],
        personal: ["Accounts"],
        settings: ["Instance", "Workspace", "Integrations", "Account"],
      });
      const settingsGroupLabels = tree.settingsArea.groups.map((g) => g.label);
      expect(settingsGroupLabels.indexOf("Workspace")).toBeLessThan(settingsGroupLabels.indexOf("Integrations"));
      expect(settingsGroupLabels.indexOf("Integrations")).toBeLessThan(settingsGroupLabels.indexOf("Account"));
    });

    it("respects role gating for menu items", () => {
      const menus: MenuItem[] = [
        { id: "overview", label: "Overview", path: "/overview", routeKey: "/overview", icon: "layout-dashboard", category: "Workspace" },
        { id: "admin-only", label: "Admin Tool", path: "/admin-tool", routeKey: "/admin-tool", icon: "key", category: "System", requiredRole: "admin" },
      ];

      const memberTree = NavigationTree.build({
        menus,
        role: "member",
        isInstanceAdmin: false,
      });
      const memberItems = memberTree.areas.flatMap((a) => a.groups.flatMap((g) => g.items.map((i) => i.id)));
      expect(memberItems).not.toContain("admin-only");

      const adminTree = NavigationTree.build({
        menus,
        role: "admin",
        isInstanceAdmin: false,
      });
      const adminItems = adminTree.areas.flatMap((a) => a.groups.flatMap((g) => g.items.map((i) => i.id)));
      expect(adminItems).toContain("admin-only");
    });

    it("hides items owned by disabled plugins", () => {
      const plugins: PluginInfo[] = [
        {
          key: "links",
          title: "Links",
          enabled: false,
          menus: [{ id: "links", label: "Links", path: "/links", routeKey: "/links", icon: "link-2", category: "Marketing" }],
        },
      ];

      const menus: MenuItem[] = [
        { id: "overview", label: "Overview", path: "/overview", routeKey: "/overview", icon: "layout-dashboard", category: "Workspace" },
        { id: "links", label: "Links", path: "/links", routeKey: "/links", icon: "link-2", category: "Marketing" },
      ];

      const tree = NavigationTree.build({
        menus,
        plugins,
      });

      const allItems = tree.areas.flatMap((a) => a.groups.flatMap((g) => g.items.map((i) => i.path)));
      expect(allItems).not.toContain("/links");
      expect(tree.disabledPaths.has("/links")).toBe(true);
      expect(tree.disabledPlugins.has("links")).toBe(true);
    });

    it("filters Instance group from settings for non-instance admins", () => {
      const nonAdminTree = NavigationTree.build({ isInstanceAdmin: false });
      expect(nonAdminTree.settingsArea.groups.some((g) => g.label === "Instance")).toBe(false);

      const adminTree = NavigationTree.build({ isInstanceAdmin: true });
      expect(adminTree.settingsArea.groups.some((g) => g.label === "Instance")).toBe(true);
    });

    it("assembles menus into areas prioritized by declared area metadata", () => {
      const menus: MenuItem[] = [
        { id: "s3", label: "Object Storage", path: "/storage", routeKey: "/storage", icon: "hard-drive", category: "Storage", area: "assets" },
        { id: "pg", label: "PostgreSQL", path: "/databases", routeKey: "/databases", icon: "database", category: "Databases", area: "assets" },
        { id: "links", label: "Links", path: "/links", routeKey: "/links", icon: "link-2", category: "Marketing", area: "operations" },
      ];

      const tree = NavigationTree.build({
        menus,
        plugins: [],
        pluginAreas: [],
        backendLoaded: true,
      });

      const assets = tree.findArea("assets");
      expect(assets).toBeDefined();
      const assetsItems = assets!.groups.flatMap((g) => g.items.map((i) => i.id));
      expect(assetsItems).toContain("s3");
      expect(assetsItems).toContain("pg");

      const ops = tree.findArea("operations");
      expect(ops).toBeDefined();
      const opsItems = ops!.groups.flatMap((g) => g.items.map((i) => i.id));
      expect(opsItems).toContain("links");
    });
  });

  describe("path & active area resolution", () => {
    const menus: MenuItem[] = [
      { id: "overview", label: "Overview", path: "/overview", routeKey: "/overview", icon: "layout-dashboard", category: "Workspace" },
      { id: "links", label: "Links", path: "/links", routeKey: "/links", icon: "link-2", category: "Marketing" },
      { id: "domains", label: "DNS", path: "/domains", routeKey: "/domains", icon: "globe", category: "Network", area: "assets" },
    ];

    const tree = NavigationTree.build({ menus });

    it("resolves areaForPath via longest-prefix matching", () => {
      expect(tree.areaForPath("/overview")).toBe("operations");
      expect(tree.areaForPath("/links")).toBe("operations");
      expect(tree.areaForPath("/links/edit/1")).toBe("operations");
      expect(tree.areaForPath("/domains")).toBe("assets");
      expect(tree.areaForPath("/domains/records")).toBe("assets");
      expect(tree.areaForPath("/settings/general")).toBe("settings");
      expect(tree.areaForPath("/help/guide")).toBe("help");
      expect(tree.areaForPath("/unknown-route")).toBe("operations");
    });

    it("identifies settings and help paths", () => {
      expect(tree.isSettingsPath("/settings")).toBe(true);
      expect(tree.isSettingsPath("/settings/profile")).toBe(true);
      expect(tree.isSettingsPath("/overview")).toBe(false);

      expect(tree.isHelpPath("/help")).toBe(true);
      expect(tree.isHelpPath("/help/getting-started")).toBe(true);
      expect(tree.isHelpPath("/admin/help/api")).toBe(true);
      expect(tree.isHelpPath("/overview")).toBe(false);
    });

    it("resolves active area and current area", () => {
      expect(tree.resolveActiveArea("/settings/profile")).toBe("settings");
      expect(tree.resolveActiveArea("/help/quickstart")).toBe("help");
      expect(tree.resolveActiveArea("/domains")).toBe("assets");

      const opsArea = tree.getCurrentArea("operations");
      expect(opsArea.id).toBe("operations");
      const settingsArea = tree.getCurrentArea("settings");
      expect(settingsArea.id).toBe("settings");
    });
  });
});
