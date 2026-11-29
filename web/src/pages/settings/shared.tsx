import { useEffect, useState } from "react";
import { api, Settings as SettingsData } from "../../api";

export function useSettingsData() {
  const [s, setS] = useState<SettingsData | null>(null);
  const reload = () => api.settings().then(setS);
  useEffect(() => { reload(); }, []);
  return { s, reload };
}
