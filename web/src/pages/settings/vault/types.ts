import type { VaultCategorySchema, VaultItemMeta, VaultProviderSchema } from "../../../api/types";

export type VaultTab = "all" | "integrations" | "secrets" | "logins" | "tokens";

export const VAULT_ENVIRONMENTS = ["default", "prod", "staging", "dev"] as const;
export type VaultEnvironment = (typeof VAULT_ENVIRONMENTS)[number];

export function deriveItemTypeSets(schemas: VaultCategorySchema[]): {
  secrets: Set<string>;
  logins: Set<string>;
} {
  const secrets = new Set<string>();
  const logins = new Set<string>();
  for (const cat of schemas) {
    const target = cat.itemType === "kv_secret" ? secrets : cat.itemType === "login" ? logins : null;
    if (!target) continue;
    for (const provider of cat.providers) {
      target.add(provider.itemType);
    }
  }
  return { secrets, logins };
}

export function resolveTabFromCategory(category: string | null): {
  tab: VaultTab;
  providerType: string;
} {
  const norm = (category ?? "").trim().toLowerCase();
  if (!norm) return { tab: "all", providerType: "" };
  if (norm === "integrations") return { tab: "integrations", providerType: "" };
  if (norm === "secrets" || norm === "infra") {
    return { tab: "secrets", providerType: "" };
  }
  if (norm === "vault_items" || norm === "logins" || norm === "2fa") {
    return { tab: "logins", providerType: "" };
  }
  if (norm === "tokens") {
    return { tab: "tokens", providerType: "" };
  }
  return { tab: "integrations", providerType: norm };
}

export function findSchemaForItem(
  schemas: VaultCategorySchema[],
  item: Pick<VaultItemMeta, "itemType" | "providerType" | "provider">,
): VaultProviderSchema | undefined {
  const p = (item.provider ?? "").toLowerCase().trim();
  const pt = (item.providerType ?? "").toLowerCase().trim();
  const it = (item.itemType ?? "").toLowerCase().trim();
  for (const cat of schemas) {
    for (const ps of cat.providers) {
      if (p && ps.id === p && (!pt || ps.providerType === pt)) return ps;
      if (!p && it && ps.id === it) return ps;
    }
  }
  return undefined;
}

export function itemMatchesTab(
  item: VaultItemMeta,
  tab: VaultTab,
  providerTypeFilter: string,
  sets: { secrets: Set<string>; logins: Set<string> },
): boolean {
  if (tab === "all") return true;
  if (tab === "integrations") {
    if (item.itemType !== "integration") return false;
    if (providerTypeFilter && (item.providerType ?? "").toLowerCase() !== providerTypeFilter) {
      return false;
    }
    return true;
  }
  if (tab === "secrets") {
    return sets.secrets.has(item.itemType);
  }
  if (tab === "logins") {
    return sets.logins.has(item.itemType);
  }
  return false;
}

export function looksSecretFieldKey(key: string): boolean {
  const lk = key.toLowerCase();
  return [
    "secret",
    "password",
    "token",
    "private",
    "apikey",
    "api_key",
    "seed",
    "cookie",
    "passphrase",
    "credential",
    "value",
  ].some((marker) => lk.includes(marker));
}
