import { useEffect, useState } from "react";
import { useNotificationChannelForm } from "@octarq/plugin-sdk";

export interface CommunicationIntegration {
  id: number;
  name: string;
  provider: string;
}

export function useCommunicationIntegrations(provider: string, clearKeys: string[] = []) {
  const { config, updateConfig } = useNotificationChannelForm();
  const [integrations, setIntegrations] = useState<CommunicationIntegration[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    fetch("/api/vault/items?provider_type=communication", { credentials: "same-origin" })
      .then((res) => (res.ok ? res.json() : []))
      .then((data: unknown) => {
        if (cancelled) return;
        const list = Array.isArray(data)
          ? (data as CommunicationIntegration[]).filter((item) => item.provider === provider)
          : [];
        setIntegrations(list);
        const cfg = (config ?? {}) as Record<string, unknown>;
        const selected = cfg.integrationId;
        if (list.length > 0 && !list.some((item) => item.id === selected)) {
          updateConfig("integrationId", list[0].id);
        }
        for (const key of clearKeys) {
          if (cfg[key]) updateConfig(key, undefined);
        }
        setLoading(false);
      })
      .catch(() => {
        if (!cancelled) {
          setIntegrations([]);
          setLoading(false);
        }
      });
    return () => {
      cancelled = true;
    };
  }, []);

  return { integrations, loading };
}
