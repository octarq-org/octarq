/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_OCTARQ_PLUGINS?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}

interface Window {
  __octarqRouteContractErrors?: string[];
  __octarqRouteContractRuns?: { menus: number; docs: number; instanceMenus: number };
  __octarqAuditInstanceMenus?: (menus: import("./api").MenuItem[]) => string[];
  __octarqOpenableRoutes?: () => string[];
}
