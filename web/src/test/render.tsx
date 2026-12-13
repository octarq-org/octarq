import type { ReactElement } from "react";
import { render } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { RoleProvider, type CurrentRole } from "@octarq/plugin-sdk";
import { I18nProvider } from "../i18n";

export function createTestQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: false, refetchOnWindowFocus: false, staleTime: 0, gcTime: 0 },
    },
  });
}

export interface RenderOptions {
  route?: string;
  routePath?: string;
  router?: boolean;
  role?: CurrentRole;
  queryClient?: QueryClient;
}

export function renderWithProviders(ui: ReactElement, options: RenderOptions = {}) {
  let tree: ReactElement = ui;
  if (options.routePath) {
    tree = (
      <Routes>
        <Route path={options.routePath} element={tree} />
      </Routes>
    );
  }
  if (options.router || options.route || options.routePath) {
    tree = <MemoryRouter initialEntries={[options.route ?? "/"]}>{tree}</MemoryRouter>;
  }
  if (options.role) {
    tree = <RoleProvider value={options.role}>{tree}</RoleProvider>;
  }
  if (options.queryClient) {
    tree = <QueryClientProvider client={options.queryClient}>{tree}</QueryClientProvider>;
  }
  return render(<I18nProvider>{tree}</I18nProvider>);
}
