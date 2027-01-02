import { lazy, type ReactNode } from "react";
import { Navigate } from "react-router-dom";
import type { LucideIcon } from "lucide-react";
import { Bell, Blocks, ClipboardCheck, KeyRound, Palette, Puzzle, Settings, Shield, User, Users, Webhook } from "lucide-react";
import { InstanceExitRedirect } from "../instance/redirect";

const PluginsSettings = lazy(() => import("./plugins").then((m) => ({ default: m.PluginsSettings })));
const GeneralSettings = lazy(() => import("./general").then((m) => ({ default: m.GeneralSettings })));
const IntegrationsVaultPage = lazy(() => import("./vault/IntegrationsVaultPage").then((m) => ({ default: m.IntegrationsVaultPage })));
const WebhooksSettings = lazy(() => import("./webhooks").then((m) => ({ default: m.WebhooksSettings })));
const NotificationChannels = lazy(() => import("./notifications").then((m) => ({ default: m.NotificationChannels })));
const PreferencesPage = lazy(() => import("../notifications").then((m) => ({ default: m.PreferencesPage })));
const OrgMembersManager = lazy(() => import("./members").then((m) => ({ default: m.OrgMembersManager })));
const SecuritySettings = lazy(() => import("./security").then((m) => ({ default: m.SecuritySettings })));
const ProfileSettings = lazy(() => import("../PersonalSettings").then((m) => ({ default: m.ProfileSettings })));
const ApiTokens = lazy(() => import("../PersonalSettings").then((m) => ({ default: m.ApiTokens })));
const AppearanceSettings = lazy(() => import("./appearance").then((m) => ({ default: m.AppearanceSettings })));
const ApprovalSettings = lazy(() => import("./approvals").then((m) => ({ default: m.ApprovalSettings })));

export const SETTINGS_NAV_GROUPS = ["Workspace", "Integrations", "Account"] as const;
export type SettingsNavGroup = (typeof SETTINGS_NAV_GROUPS)[number];

export interface SettingsRouteNav {
  id: string;
  label: string;
  Icon: LucideIcon;
  group: SettingsNavGroup;
}

export interface SettingsRouteEntry {
  path: string;
  element: ReactNode;
  nav?: SettingsRouteNav;
}

export const SETTINGS_ROUTES: SettingsRouteEntry[] = [
  { path: "/", element: <Navigate to="/settings/general" replace /> },
  { path: "/general", element: <GeneralSettings />, nav: { id: "general", label: "General", Icon: Settings, group: "Workspace" } },
  { path: "/approvals", element: <ApprovalSettings />, nav: { id: "approvals", label: "Approvals", Icon: ClipboardCheck, group: "Workspace" } },
  { path: "/plugins", element: <PluginsSettings />, nav: { id: "plugins", label: "Features", Icon: Puzzle, group: "Workspace" } },
  { path: "/integrations", element: <IntegrationsVaultPage />, nav: { id: "integrations", label: "Integrations Hub", Icon: Blocks, group: "Integrations" } },
  { path: "/webhooks", element: <WebhooksSettings />, nav: { id: "webhooks", label: "Webhooks & Relays", Icon: Webhook, group: "Integrations" } },
  { path: "/notifications", element: <NotificationChannels />, nav: { id: "notifications", label: "Notifications & Alerts", Icon: Bell, group: "Integrations" } },
  { path: "/notifications/preferences", element: <Navigate to="/settings/notifications?tab=preferences" replace /> },
  { path: "/personal/notifications", element: <PreferencesPage /> },
  { path: "/members", element: <OrgMembersManager />, nav: { id: "members", label: "Members", Icon: Users, group: "Workspace" } },
  { path: "/instance/*", element: <InstanceExitRedirect /> },
  { path: "/auth", element: <InstanceExitRedirect to="/instance/auth" /> },
  { path: "/license", element: <InstanceExitRedirect to="/instance/license" /> },
  { path: "/profile", element: <ProfileSettings />, nav: { id: "profile", label: "My Profile", Icon: User, group: "Account" } },
  { path: "/security", element: <SecuritySettings />, nav: { id: "security", label: "Security", Icon: Shield, group: "Account" } },
  { path: "/tokens", element: <ApiTokens />, nav: { id: "tokens", label: "API Tokens", Icon: KeyRound, group: "Account" } },
  { path: "/appearance", element: <AppearanceSettings />, nav: { id: "appearance", label: "Appearance", Icon: Palette, group: "Account" } },
];

export function settingsNavGroups() {
  return SETTINGS_NAV_GROUPS.map((label) => ({
    label,
    items: SETTINGS_ROUTES.filter((route) => route.nav?.group === label).map((route) => ({
      id: route.nav!.id,
      label: route.nav!.label,
      Icon: route.nav!.Icon,
      path: `/settings${route.path}`,
    })),
  }));
}
