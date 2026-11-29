import { uiInstanceRoutes, uiRoutes } from "@octarq/plugin-sdk";
import { matchPath } from "react-router-dom";
import { APP_ROUTE_TABLE } from "./appRouteTable";
import { SETTINGS_ROUTES } from "../pages/settings/routes";

export function normalizeRouteKey(path: string): string {
  let key = (path ?? "").trim();
  const cut = key.search(/[?#]/);
  if (cut >= 0) key = key.slice(0, cut).trim();
  key = `/${key.replace(/^\/+/, "")}`;
  while (key.length > 1 && key.endsWith("/")) key = key.slice(0, -1);
  return key;
}

export function registeredRoutePatterns(): string[] {
  const shell: string[] = [];
  const seen = new Set<string>();
  const pushShell = (pattern: string) => {
    if (seen.has(pattern)) return;
    seen.add(pattern);
    shell.push(pattern);
  };
  for (const route of APP_ROUTE_TABLE) {
    if (route.ownsShell === false) continue;
    const pattern = normalizeRouteKey(route.path);
    pushShell(pattern.endsWith("/*") ? pattern.slice(0, -2) : pattern);
  }
  for (const route of SETTINGS_ROUTES) {
    pushShell(normalizeRouteKey(`/settings${route.path}`));
  }
  return [...shell, ...uiRoutes().map((route) => normalizeRouteKey(route.path))];
}

function staticPrefix(pattern: string): string | null {
  const segments = pattern.split("/").filter(Boolean);
  const prefix: string[] = [];
  for (let i = 0; i < segments.length; i += 1) {
    const segment = segments[i];
    if (segment.startsWith(":") || segment.includes("*")) {
      const rest = segments.slice(i);
      if (!rest.every((part) => part.startsWith(":") || part.includes("*"))) return null;
      return prefix.length > 0 ? `/${prefix.join("/")}` : "/";
    }
    prefix.push(segment);
  }
  return null;
}

export type RouteMatchMode = "exact" | "prefix";

export function routeKeyMatchesPattern(
  key: string,
  pattern: string,
  mode: RouteMatchMode = "prefix",
): boolean {
  const normalizedKey = normalizeRouteKey(key);
  const normalizedPattern = normalizeRouteKey(pattern);
  if (normalizedPattern === "/") return normalizedKey === "/";
  if (matchPath({ path: normalizedPattern, end: true }, normalizedKey)) return true;
  if (mode === "exact") return false;
  if (!normalizedPattern.includes(":") && !normalizedPattern.includes("*")) return false;
  if (matchPath({ path: normalizedPattern, end: false }, normalizedKey)) return true;
  const prefix = staticPrefix(normalizedPattern);
  if (prefix === null) return false;
  return normalizedKey === prefix || normalizedKey.startsWith(`${prefix}/`);
}

export function matchRegisteredRoute(
  key: string,
  patterns: string[] = registeredRoutePatterns(),
  mode: RouteMatchMode = "prefix",
): string | undefined {
  const normalizedKey = normalizeRouteKey(key);
  for (const pattern of patterns) {
    if (routeKeyMatchesPattern(normalizedKey, pattern, mode)) return normalizeRouteKey(pattern);
  }
  return undefined;
}

export function registeredInstancePatterns(): string[] {
  return uiInstanceRoutes().map((route) => normalizeRouteKey(route.path));
}

export function openableRoutePatterns(): string[] {
  return registeredRoutePatterns().filter(
    (pattern) =>
      pattern !== "/" &&
      !pattern.includes(":") &&
      !pattern.includes("*") &&
      !pattern.startsWith("/admin/invite") &&
      !pattern.startsWith("/admin/reset"),
  );
}
