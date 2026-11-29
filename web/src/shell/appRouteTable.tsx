import { lazy, type ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { resolvePostLoginNavigation } from "./loginRedirect";

function RootRedirect() {
  const location = useLocation();
  const next = new URLSearchParams(location.search).get("next");
  const dest = resolvePostLoginNavigation(next, location.pathname);
  if (dest.type === "external") {
    if (typeof window !== "undefined") {
      window.location.replace(dest.url);
    }
    return null;
  }
  return <Navigate to={dest.path} replace />;
}

const OverviewPage = lazy(() => import("../pages/Overview"));
const SettingsPage = lazy(() => import("../pages/Settings"));
const NotificationsPage = lazy(() => import("../pages/notifications"));
const DataPage = lazy(() => import("../pages/data"));
const InviteAcceptPage = lazy(() => import("../pages/InviteAccept"));
const ResetPasswordPage = lazy(() => import("../pages/ResetPassword"));

export interface AppRouteEntry {
  path: string;
  element: ReactNode;
  ownsShell?: boolean;
}

export const APP_ROUTE_TABLE: AppRouteEntry[] = [
  { path: "/", element: <RootRedirect /> },
  { path: "/login", element: <RootRedirect />, ownsShell: false },
  { path: "/onboarding", element: <Navigate to="/overview" replace /> },
  { path: "/overview", element: <OverviewPage /> },
  { path: "/notifications/*", element: <NotificationsPage /> },
  { path: "/settings/*", element: <SettingsPage /> },
  { path: "/data/:slug", element: <DataPage /> },
  { path: "/admin/invite/accept", element: <InviteAcceptPage /> },
  { path: "/admin/reset", element: <ResetPasswordPage /> },
];

export const APP_ROUTE_PATHS: string[] = APP_ROUTE_TABLE
  .filter((route) => route.ownsShell !== false)
  .map((route) => route.path);
