import {
  Component,
  ReactNode,
  createContext,
  useContext,
  useMemo,
  useState,
} from "react";
import { LoadFailure, LockedFeature, PluginGateContext, usePluginGateContext } from "@octarq/plugin-sdk";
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

function GateFallback({
  status,
  plugin,
  route,
  onRetry,
}: {
  status: number;
  plugin: UIPlugin;
  route: UIRoute;
  onRetry?: () => void;
}) {
  const { disabledPlugins, disabledPaths } = usePluginGateContext();

  if (status === 402) {
    const tier = route.requiredTier === "elite" ? "elite" : "pro";
    return <LockedFeature status={402} tier={tier} feature={plugin.name} />;
  }
  if (status === 403) return <AccessDenied plugin={plugin} />;
  if (status === 404) {
    return isPluginDisabled(disabledPlugins, plugin) || disabledPaths.has(route.path) ? (
      <PluginDisabled plugin={plugin} />
    ) : (
      <PluginUnavailable plugin={plugin} />
    );
  }
  return <LoadFailure status={status} feature={plugin.name} onRetry={onRetry} />;
}

class GateBoundary extends Component<
  { plugin: UIPlugin; route: UIRoute; children: ReactNode },
  { status: number | null; error: unknown | null }
> {
  state: { status: number | null; error: unknown | null } = { status: null, error: null };
  static getDerivedStateFromError(error: unknown) {
    const status = (error as { status?: unknown })?.status;
    return typeof status === "number" ? { status, error } : { status: null, error };
  }
  reset = () => {
    this.setState({ status: null, error: null });
  };
  render() {
    if (this.state.status !== null) {
      return (
        <GateFallback
          status={this.state.status}
          plugin={this.props.plugin}
          route={this.props.route}
          onRetry={this.reset}
        />
      );
    }
    if (this.state.error !== null) {
      return (
        <LoadFailure
          error={this.state.error}
          status={0}
          feature={this.props.plugin.name}
          onRetry={this.reset}
        />
      );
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
  if (status !== null) {
    return (
      <GateFallback
        status={status}
        plugin={plugin}
        route={route}
        onRetry={() => setStatus(null)}
      />
    );
  }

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
