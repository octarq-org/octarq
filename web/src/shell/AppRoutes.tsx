import { lazy, Suspense } from "react";
import { Route, Routes } from "react-router-dom";
import { RouteFallback } from "@octarq/plugin-sdk";
import { PluginGateContext, type PluginGateContextValue } from "../plugins/PluginGate";
import { pluginRouteElements, PluginUnavailable } from "../plugins/PluginRoutes";
import { APP_ROUTE_TABLE } from "./appRouteTable";

const DevWorkbench = import.meta.env.DEV ? lazy(() => import("../dev/workbench")) : null;

export interface AppRoutesProps {
  pluginGateCtxValue: PluginGateContextValue;
}

export function AppRoutes({ pluginGateCtxValue }: AppRoutesProps) {
  return (
    <Suspense fallback={<RouteFallback />}>
      <PluginGateContext.Provider value={pluginGateCtxValue}>
        <Routes>
          {APP_ROUTE_TABLE.map((route) => (
            <Route key={route.path} path={route.path} element={route.element} />
          ))}
          {pluginRouteElements()}
          {DevWorkbench && <Route path="/_dev/workbench" element={<DevWorkbench />} />}
          <Route path="*" element={<PluginUnavailable />} />
        </Routes>
      </PluginGateContext.Provider>
    </Suspense>
  );
}
