import { Suspense } from "react";
import { Route, matchPath } from "react-router-dom";
import { RouteFallback, RouteGateCard, uiPlugins, uiRoutes } from "@octarq/plugin-sdk";
import type { UIPlugin } from "@octarq/plugin-sdk";
import { useCurrentRole, roleSatisfies } from "../shell/role";
import { PluginGate } from "./PluginGate";

export function PluginUnavailable({ plugin }: { plugin?: UIPlugin }) {
  return <RouteGateCard state="unavailable" pluginName={plugin?.name} />;
}

export function PluginDisabled({ plugin }: { plugin: UIPlugin }) {
  const roleCtx = useCurrentRole();
  const canEnable = roleSatisfies("admin", roleCtx.role, roleCtx.isInstanceAdmin);
  return <RouteGateCard state="disabled" pluginName={plugin.name} canEnablePlugin={canEnable} />;
}

export function AccessDenied({ plugin }: { plugin: UIPlugin }) {
  return <RouteGateCard state="denied" pluginName={plugin.name} />;
}

export function routeLayoutFor(
  routes: { path: string; layout?: "default" | "full" }[],
  pathname: string,
): "default" | "full" {
  for (const route of routes) {
    if (route.layout !== "full") continue;
    if (matchPath({ path: route.path, end: true }, pathname)) return "full";
  }
  return "default";
}

export function pluginRouteLayout(pathname: string): "default" | "full" {
  return routeLayoutFor(uiRoutes(), pathname);
}

export function pluginRouteElements() {
  return uiPlugins().flatMap((plugin) =>
    plugin.routes.map((route) => {
      const Page = route.Component;
      return (
        <Route
          key={route.path}
          path={route.path}
          element={
            <PluginGate plugin={plugin} route={route}>
              <Suspense fallback={<RouteFallback />}>
                <Page />
              </Suspense>
            </PluginGate>
          }
        />
      );
    }),
  );
}
