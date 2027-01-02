import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { useNavigate } from "react-router-dom";
import {
  Button,
  IntegrationConfigProvider,
  toast,
  type IntegrationConfigFn,
  type IntegrationConfigOptions,
  type IntegrationConfigResult,
} from "@octarq/plugin-sdk";
import { api } from "../../../api";
import type {
  VaultCategorySchema,
  VaultCollection,
  VaultItemMeta,
} from "../../../api/types";
import { useTranslation } from "../../../i18n";
import { findSchemaForItem } from "./types";
import { VaultItemModal } from "./VaultItemModal";

interface PendingConfigState {
  key: number;
  opts: IntegrationConfigOptions;
  schemas: VaultCategorySchema[];
  collections: VaultCollection[];
  editingItem: VaultItemMeta | null;
  defaultProviderType?: string;
  defaultProviderId?: string;
  testable: boolean;
}

export function IntegrationConfigBridge({ children }: { children: ReactNode }) {
  const navigate = useNavigate();
  const { t } = useTranslation();
  const [pending, setPending] = useState<PendingConfigState | null>(null);
  const activeResolveRef = useRef<((res: IntegrationConfigResult) => void) | null>(null);
  const requestIdRef = useRef(0);

  const settle = useCallback((result: IntegrationConfigResult) => {
    const resolve = activeResolveRef.current;
    activeResolveRef.current = null;
    setPending(null);
    resolve?.(result);
  }, []);

  const open = useCallback<IntegrationConfigFn>(
    (opts) =>
      new Promise<IntegrationConfigResult>((resolve) => {
        activeResolveRef.current?.({ saved: false });
        setPending(null);
        activeResolveRef.current = resolve;
        const reqId = ++requestIdRef.current;

        void Promise.all([
          api.vaultSchemas(),
          api.vaultCollections(),
          api.vaultItems({ scope: "org" }),
        ])
          .then(([schemasRaw, collectionsRaw, itemsRaw]) => {
            if (requestIdRef.current !== reqId || activeResolveRef.current !== resolve) {
              return;
            }
            const schemas = Array.isArray(schemasRaw) ? schemasRaw : [];
            const collections = Array.isArray(collectionsRaw) ? collectionsRaw : [];
            const items = Array.isArray(itemsRaw) ? itemsRaw : [];

            let editingItem: VaultItemMeta | null = null;
            const mode = opts.mode ?? "edit-or-create";

            if (opts.itemId !== undefined) {
              const found = items.find((item) => item.id === opts.itemId);
              if (!found) {
                toast.error(t("vault.itemNotFound"));
                settle({ saved: false });
                return;
              }
              editingItem = found;
            } else if (mode === "edit") {
              toast.error(t("vault.itemNotFound"));
              settle({ saved: false });
              return;
            } else if (mode === "edit-or-create" && opts.provider) {
              const targetCategory = opts.category.toLowerCase();
              const targetProvider = opts.provider.toLowerCase();
              const matching = items.filter(
                (item) =>
                  (item.providerType ?? "").toLowerCase() === targetCategory &&
                  (item.provider ?? "").toLowerCase() === targetProvider,
              );
              editingItem =
                matching.find((item) => item.isDefault) ??
                matching.reduce<VaultItemMeta | null>(
                  (best, item) => (!best || item.id > best.id ? item : best),
                  null,
                );
            }

            const matchedCategory = schemas.find(
              (c) => c.key.toLowerCase() === opts.category.toLowerCase(),
            );
            const matchedProvider = opts.provider
              ? matchedCategory?.providers.find(
                  (p) => p.id.toLowerCase() === opts.provider!.toLowerCase(),
                )
              : undefined;
            const editingSchema = editingItem
              ? findSchemaForItem(schemas, editingItem)
              : undefined;

            setPending({
              key: reqId,
              opts,
              schemas,
              collections,
              editingItem,
              defaultProviderType: matchedCategory?.key ?? opts.category,
              defaultProviderId: matchedProvider?.id ?? opts.provider,
              testable: Boolean(editingSchema?.testable),
            });
          })
          .catch((err: unknown) => {
            if (requestIdRef.current !== reqId || activeResolveRef.current !== resolve) {
              return;
            }
            const msg = err instanceof Error ? err.message : t("vault.loadFailed");
            toast.error(msg);
            settle({ saved: false });
          });
      }),
    [settle, t],
  );

  useEffect(() => {
    return () => {
      requestIdRef.current += 1;
      activeResolveRef.current?.({ saved: false });
      activeResolveRef.current = null;
    };
  }, []);

  const handleManageAll = () => {
    if (!pending) return;
    const category = pending.opts.category;
    settle({ saved: false });
    navigate(`/settings/integrations?category=${encodeURIComponent(category)}`);
  };

  return (
    <IntegrationConfigProvider handler={open}>
      {children}
      {pending && (
        <VaultItemModal
          key={pending.key}
          schemas={pending.schemas}
          collections={pending.collections}
          editingItem={pending.editingItem}
          defaultTab="integrations"
          defaultProviderType={pending.defaultProviderType}
          defaultProviderId={pending.defaultProviderId}
          title={pending.opts.title}
          showTestConnection={Boolean(pending.editingItem && pending.testable)}
          onTestConnection={
            pending.editingItem && pending.testable
              ? (id) => api.testVaultItem(id)
              : undefined
          }
          footerLeft={
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={handleManageAll}
            >
              {`${t("vault.manageAllIntegrations")} →`}
            </Button>
          }
          onClose={() => settle({ saved: false })}
          onSaved={(saved) =>
            settle({
              saved: true,
              itemId: saved.id,
              provider: saved.provider,
              name: saved.name,
            })
          }
        />
      )}
    </IntegrationConfigProvider>
  );
}
