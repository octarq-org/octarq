import { useCallback, useEffect, useRef, useState } from "react";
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
  const mountedRef = useRef(true);
  const configRef = useRef(config);
  configRef.current = config;
  const updateConfigRef = useRef(updateConfig);
  updateConfigRef.current = updateConfig;
  const clearKeysRef = useRef(clearKeys);
  clearKeysRef.current = clearKeys;

  const load = useCallback(
    async (preferredId?: number) => {
      try {
        const res = await fetch("/api/vault/items?provider_type=communication", {
          credentials: "same-origin",
        });
        const data: unknown = res.ok ? await res.json() : [];
        if (!mountedRef.current) return;
        const list = Array.isArray(data)
          ? (data as CommunicationIntegration[]).filter((item) => item.provider === provider)
          : [];
        setIntegrations(list);
        const cfg = (configRef.current ?? {}) as Record<string, unknown>;
        const selected = cfg.integrationId;
        if (preferredId !== undefined && list.some((item) => item.id === preferredId)) {
          updateConfigRef.current("integrationId", preferredId);
        } else if (list.length > 0 && !list.some((item) => item.id === selected)) {
          updateConfigRef.current("integrationId", list[0].id);
        }
        for (const key of clearKeysRef.current) {
          if (cfg[key]) updateConfigRef.current(key, undefined);
        }
      } catch {
        if (mountedRef.current) {
          setIntegrations([]);
        }
      } finally {
        if (mountedRef.current) {
          setLoading(false);
        }
      }
    },
    [provider],
  );

  useEffect(() => {
    mountedRef.current = true;
    void load();
    return () => {
      mountedRef.current = false;
    };
  }, [load]);

  return { integrations, loading, reload: load };
}
