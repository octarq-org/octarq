import {
  Component,
  ReactNode,
  createContext,
  useContext,
  useMemo,
  useState,
} from "react";
import { LockedFeature, PluginGateContext, usePluginGateContext } from "@octarq/plugin-sdk";
import type { UIPlugin, UIRoute, PluginGateContextValue } from "@octarq/plugin-sdk";
import { AccessDenied, PluginUnavailable, PluginDisabled } from "./PluginRoutes";
import { roleSatisfies, useCurrentRole } from "../shell/role";

export { PluginGateContext };
export type { PluginGateContextValue };

export interface PluginRouteGateContextValue {
  degrade: (status: number) => void;
  requiredTier?: string;
}

const PluginRouteGateContext = createContext<PluginRouteGateContextValue | null>(null);

export function usePluginGate(): PluginRouteGateContextValue {
  return useContext(PluginRouteGateContext) ?? { degrade: () => {} };
}

function isPluginDisabled(disabledPlugins: Set<string>, plugin: UIPlugin): boolean {
  return disabledPlugins.has(plugin.name);
}

function GateFallback({ status, plugin, route }: { status: number; plugin: UIPlugin; route: UIRoute }) {
  const { disabledPlugins, disabledPaths } = usePluginGateContext();

  if (status === 402) return <LockedFeature status={402} feature={plugin.name} />;
  if (status === 403) return <AccessDenied plugin={plugin} />;
  if (status === 404 && (isPluginDisabled(disabledPlugins, plugin) || disabledPaths.has(route.path))) {
    return <PluginDisabled plugin={plugin} />;
  }
  return <PluginUnavailable plugin={plugin} />;
}

class GateBoundary extends Component<
  { plugin: UIPlugin; route: UIRoute; children: ReactNode },
  { status: number | null }
> {
  state: { status: number | null } = { status: null };
  static getDerivedStateFromError(error: unknown) {
    const status = (error as { status?: unknown })?.status;
    return { status: typeof status === "number" ? status : 404 };
  }
  render() {
    if (this.state.status !== null) {
      return <GateFallback status={this.state.status} plugin={this.props.plugin} route={this.props.route} />;
    }
    return this.props.children;
  }
}

export function PluginGate({
  plugin,
  route,
  children,
}: {
  plugin: UIPlugin;
  route: UIRoute;
  children: ReactNode;
}) {
  const [status, setStatus] = useState<number | null>(null);
  const { role, isInstanceAdmin } = useCurrentRole();
  const { disabledPlugins, disabledPaths, loaded } = usePluginGateContext();

  const ctx = useMemo<PluginRouteGateContextValue>(
    () => ({ degrade: setStatus, requiredTier: route.requiredTier }),
    [route.requiredTier],
  );
  if (status !== null) return <GateFallback status={status} plugin={plugin} route={route} />;

  if (loaded && (isPluginDisabled(disabledPlugins, plugin) || disabledPaths.has(route.path))) {
    return <PluginDisabled plugin={plugin} />;
  }
  if (!roleSatisfies(route.requiredRole, role, isInstanceAdmin)) {
    return <GateFallback status={403} plugin={plugin} route={route} />;
  }
  return (
    <PluginRouteGateContext.Provider value={ctx}>
      <GateBoundary plugin={plugin} route={route}>{children}</GateBoundary>
    </PluginRouteGateContext.Provider>
  );
}
