import type { HelpDocMeta, MenuItem } from "../api";
import { matchRegisteredRoute, normalizeRouteKey, openableRoutePatterns, registeredInstancePatterns, registeredRoutePatterns } from "./routeKeys";

export const routeContractErrors: string[] = [];
export const routeContractRuns = { menus: 0, docs: 0, instanceMenus: 0 };

if (typeof window !== "undefined") {
  window.__octarqRouteContractErrors = routeContractErrors;
  window.__octarqRouteContractRuns = routeContractRuns;
  window.__octarqAuditInstanceMenus = auditInstanceMenus;
  window.__octarqOpenableRoutes = openableRoutePatterns;
}

function report(message: string): void {
  if (routeContractErrors.includes(message)) return;
  routeContractErrors.push(message);
  console.error(`[route-contract] ${message}`);
}

export function resetRouteContractErrors(): void {
  routeContractErrors.length = 0;
  routeContractRuns.menus = 0;
  routeContractRuns.docs = 0;
  routeContractRuns.instanceMenus = 0;
}

export interface RouteContractInput {
  menus?: MenuItem[];
  docs?: Pick<HelpDocMeta, "slug" | "routeKeys">[];
}

function duplicatePatterns(patterns: string[]): string[] {
  const seen = new Set<string>();
  const duplicates = new Set<string>();
  for (const pattern of patterns) {
    if (seen.has(pattern)) duplicates.add(pattern);
    seen.add(pattern);
  }
  return Array.from(duplicates);
}

export function auditRouteContract({ menus, docs }: RouteContractInput): string[] {
  const errors: string[] = [];
  const patterns = registeredRoutePatterns();

  for (const pattern of duplicatePatterns(patterns)) {
    errors.push(`route pattern "${pattern}" is registered more than once`);
  }

  if (menus) {
    routeContractRuns.menus += 1;
    for (const menu of menus) {
      if (menu.external) continue;
      const raw = (menu.routeKey ?? "").trim();
      if (!raw) {
        errors.push(`menu "${menu.id}" has an empty routeKey`);
        continue;
      }
      const key = normalizeRouteKey(raw);
      if (!matchRegisteredRoute(key, patterns, "exact")) {
        errors.push(`menu "${menu.id}" routeKey "${key}" matches no registered route`);
      }
    }
  }

  if (docs) {
    routeContractRuns.docs += 1;
    const owners = new Map<string, string>();
    for (const doc of docs) {
      for (const routeKey of doc.routeKeys ?? []) {
        if (!routeKey.trim()) continue;
        const key = normalizeRouteKey(routeKey);
        if (!matchRegisteredRoute(key, patterns)) {
          errors.push(`help doc "${doc.slug}" routeKey "${key}" matches no registered route`);
        }
        const owner = owners.get(key);
        if (owner !== undefined && owner !== doc.slug) {
          errors.push(`help docs "${owner}" and "${doc.slug}" both claim routeKey "${key}"`);
        } else {
          owners.set(key, doc.slug);
        }
      }
    }
  }

  for (const error of errors) report(error);
  return errors;
}

export function auditInstanceMenus(menus: MenuItem[]): string[] {
  routeContractRuns.instanceMenus += 1;
  const errors: string[] = [];
  const patterns = registeredInstancePatterns();
  for (const menu of menus) {
    if (menu.external) continue;
    const raw = (menu.routeKey ?? "").trim();
    if (!raw) {
      errors.push(`instance menu "${menu.id}" has an empty routeKey`);
      continue;
    }
    const key = normalizeRouteKey(raw);
    if (!matchRegisteredRoute(key, patterns, "exact")) {
      errors.push(`instance menu "${menu.id}" routeKey "${key}" matches no registered instance route`);
    }
  }
  for (const error of errors) report(error);
  return errors;
}
