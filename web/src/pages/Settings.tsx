import { RouteFallback } from "@octarq/plugin-sdk";
import { Suspense } from "react";
import { Route, Routes } from "react-router-dom";
import { SETTINGS_ROUTES } from "./settings/routes";

export default function SettingsPage() {
  return (
    <Suspense fallback={<RouteFallback />}>
      <Routes>
        {SETTINGS_ROUTES.map((route) => (
          <Route key={route.path} path={route.path} element={route.element} />
        ))}
      </Routes>
    </Suspense>
  );
}
