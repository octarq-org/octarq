import { Fragment, useEffect, useState } from "react";
import { Key, ClipboardCopy } from "lucide-react";
import {
  Badge,
  Button,
  confirmDialog,
  Field,
  FormDialog,
  Input,
  Modal,
  PageCard,
  PageEmpty,
  PageRow,
  PageRows,
  PageSection,
  PageShell,
  Select,
  Separator,
  timeAgo,
  toast,
  useFormDialog,
} from "@octarq/plugin-sdk";
import { api, ApiError, Token } from "../../api";
import { useTranslation } from "../../i18n";
import { roleSatisfies, useCurrentRole } from "../../shell/role";
import { McpConnectCard } from "../../components/McpConnectCard";

const MINT_ROLE_LABEL = {
  member: "personal.tokenRoleMember",
  admin: "personal.tokenRoleAdmin",
  owner: "personal.tokenRoleOwner",
} as const;

const SCOPE_LABEL = {
  member: "personal.tokenScopeMember",
  admin: "personal.tokenScopeAdmin",
  owner: "personal.tokenScopeOwner",
} as const;

export function ApiTokens() {
  const [tokens, setTokens] = useState<Token[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [editingToken, setEditingToken] = useState<Token | null>(null);
  const [created, setCreated] = useState<{ token: string } | null>(null);
  const { t } = useTranslation();

  async function load() {
    setLoading(true);
    try {
      setTokens(await api.tokens());
    } catch (e: unknown) {
      if (import.meta.env.DEV) console.error(e);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
  }, []);

  async function remove(id: number) {
    if (!(await confirmDialog(t("personal.revokeConfirm")))) return;
    try {
      await api.deleteToken(id);
      toast.success(t("personal.tokenRevoked"));
      load();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : t("personal.tokenRevokeFailed");
      toast.error(msg);
    }
  }

  return (
    <PageShell
      title={t("personal.tokensTitle")}
      description={t("personal.tokensDesc")}
      action={
        <Button variant="primary" size="sm" onClick={() => setCreating(true)}>
          {t("personal.newToken")}
        </Button>
      }
    >
      <PageSection>
        {loading ? (
          <PageCard>
            <div className="text-muted-foreground text-sm py-6 text-center">{t("personal.loading")}</div>
          </PageCard>
        ) : tokens.length === 0 ? (
          <PageEmpty title={t("personal.noTokens")} icon={<Key />} />
        ) : (
          <PageRows>
            {tokens.map((tokenItem, idx) => (
              <Fragment key={tokenItem.id}>
                {idx > 0 && <Separator />}
                <PageRow
                  title={
                    <span className="flex flex-wrap items-center gap-2">
                      <span>{tokenItem.name}</span>
                      <code className="rounded bg-well px-1.5 py-0.5 border border-border font-mono text-[11px] font-normal text-muted-foreground">
                        {tokenItem.prefix}…
                      </code>
                      <Badge>{t(SCOPE_LABEL[tokenItem.role || "member"])}</Badge>
                    </span>
                  }
                  description={
                    <span className="flex flex-wrap items-center gap-x-3 gap-y-1">
                      {tokenItem.note && <span>{tokenItem.note}</span>}
                      <span>{tokenItem.lastUsedAt ? t("personal.usedAgo", { time: timeAgo(tokenItem.lastUsedAt) }) : t("personal.neverUsed")}</span>
                      {tokenItem.expiresAt && (
                        <span className={new Date(tokenItem.expiresAt).getTime() < Date.now() ? "text-danger-fg font-medium" : "text-muted-foreground"}>
                          {new Date(tokenItem.expiresAt).getTime() < Date.now()
                            ? t("personal.expired")
                            : t("personal.expiresAt", { time: timeAgo(tokenItem.expiresAt) })}
                        </span>
                      )}
                    </span>
                  }
                  control={
                    <div className="flex items-center gap-1.5">
                      <Button
                        variant="secondary"
                        size="sm"
                        onClick={() => setEditingToken(tokenItem)}
                      >
                        {t("personal.edit")}
                      </Button>
                      <Button
                        variant="danger"
                        size="sm"
                        onClick={() => remove(tokenItem.id)}
                      >
                        {t("personal.revoke")}
                      </Button>
                    </div>
                  }
                />
              </Fragment>
            ))}
          </PageRows>
        )}
      </PageSection>

      <PageSection>
        <McpConnectCard tokens={tokens} />
      </PageSection>

      {created && (
        <Modal title={t("personal.tokenGeneratedTitle")} onClose={() => setCreated(null)}>
          <div className="space-y-4">
            <p className="text-xs text-muted-foreground leading-relaxed">
              {t("personal.tokenGeneratedIntro")} <span className="font-bold text-danger-fg">{t("personal.tokenGeneratedWarn")}</span>
            </p>
            <div className="break-all rounded-xl bg-well border border-border p-4 font-mono text-xs select-all leading-normal text-foreground">
              {created.token}
            </div>
            <Button
              variant="primary"
              onClick={async () => {
                await navigator.clipboard?.writeText(created.token);
                toast.success(t("personal.tokenCopied"));
              }}
              className="gap-1.5"
            >
              <ClipboardCopy className="h-4 w-4" />
              {t("personal.copyToClipboard")}
            </Button>
          </div>
        </Modal>
      )}

      {creating && (
        <CreateTokenModal
          onClose={() => setCreating(false)}
          onCreated={(raw) => {
            setCreating(false);
            setCreated({ token: raw });
            load();
          }}
        />
      )}

      {editingToken && (
        <EditTokenModal
          token={editingToken}
          onClose={() => setEditingToken(null)}
          onUpdated={() => {
            setEditingToken(null);
            load();
          }}
        />
      )}
    </PageShell>
  );
}

function CreateTokenModal({
  onClose,
  onCreated,
}: {
  onClose: () => void;
  onCreated: (rawToken: string) => void;
}) {
  const { t } = useTranslation();
  const { role: myRole, isInstanceAdmin } = useCurrentRole();
  const { form, setField, submitting, run } = useFormDialog<{
    name: string;
    note: string;
    role: "member" | "admin" | "owner";
    expiresInDays: number;
  }>({ name: "", note: "", role: "member", expiresInDays: 0 });

  const mintable = (["member", "admin", "owner"] as const).filter((r) =>
    roleSatisfies(r, myRole, isInstanceAdmin),
  );

  function submit(e: React.FormEvent) {
    e.preventDefault();
    void run(async () => {
      const res = await api.createToken({
        name: form.name,
        note: form.note,
        role: form.role,
        expiresInDays: form.expiresInDays,
      });
      toast.success(t("personal.tokenGeneratedTitle"));
      onCreated(res.token);
    }, (err) => toast.error(err instanceof ApiError ? err.message : t("personal.failed")));
  }

  return (
    <FormDialog
      title={t("personal.generateTokenTitle")}
      onClose={onClose}
      onSubmit={submit}
      submitting={submitting}
      submitDisabled={!form.name.trim()}
      submitLabel={t("personal.generateToken")}
      submittingLabel={t("personal.generating")}
      cancelLabel={t("personal.cancel")}
      footerClassName="flex justify-end gap-2.5 pt-4 border-t border-border"
    >
      <Field label={t("personal.tokenNameLabel")} hint={t("personal.tokenNameHint")}>
        <Input
          value={form.name}
          onChange={(e) => setField("name", e.target.value)}
          placeholder={t("personal.tokenNamePlaceholder")}
          required
          autoFocus
        />
      </Field>
      <Field label={t("personal.tokenRoleLabel")} hint={t("personal.tokenRoleHint")}>
        <Select
          value={form.role}
          onValueChange={(v) => setField("role", v as typeof form.role)}
          options={mintable.map((r) => ({ value: r, label: t(MINT_ROLE_LABEL[r]) }))}
        />
      </Field>
      <Field label={t("personal.tokenExpiryLabel")} hint={t("personal.tokenExpiryHint")}>
        <Select
          value={String(form.expiresInDays)}
          onValueChange={(v) => setField("expiresInDays", Number(v))}
          options={[
            { value: "0", label: t("personal.expiryNever") },
            { value: "7", label: t("personal.expiry7Days") },
            { value: "30", label: t("personal.expiry30Days") },
            { value: "90", label: t("personal.expiry90Days") },
            { value: "365", label: t("personal.expiry365Days") },
          ]}
        />
      </Field>
      <Field label={t("personal.tokenRemarksLabel")} hint={t("personal.tokenRemarksHint")}>
        <Input
          className="text-sm"
          value={form.note}
          onChange={(e) => setField("note", e.target.value)}
          placeholder={t("personal.tokenRemarksPlaceholder")}
        />
      </Field>
    </FormDialog>
  );
}

function EditTokenModal({
  token,
  onClose,
  onUpdated,
}: {
  token: Token;
  onClose: () => void;
  onUpdated: () => void;
}) {
  const { t } = useTranslation();
  const { role: myRole, isInstanceAdmin } = useCurrentRole();
  const { form, setField, submitting, run } = useFormDialog<{
    name: string;
    note: string;
    role: "member" | "admin" | "owner";
    expiryOption: string;
  }>({
    name: token.name,
    note: token.note || "",
    role: (token.role || "member") as "member" | "admin" | "owner",
    expiryOption: "keep",
  });

  const mintable = (["member", "admin", "owner"] as const).filter((r) =>
    roleSatisfies(r, myRole, isInstanceAdmin),
  );

  function submit(e: React.FormEvent) {
    e.preventDefault();
    void run(async () => {
      const d: { name?: string; note?: string; role?: "member" | "admin" | "owner"; expiresInDays?: number } = {};
      if (form.name.trim() !== token.name) d.name = form.name.trim();
      if (form.note !== (token.note || "")) d.note = form.note;
      if (form.role !== (token.role || "member")) d.role = form.role;
      if (form.expiryOption !== "keep") {
        d.expiresInDays = Number(form.expiryOption);
      }
      await api.updateToken(token.id, d);
      toast.success(t("settings.saved"));
      onUpdated();
    }, (err) => toast.error(err instanceof ApiError ? err.message : t("personal.failed")));
  }

  return (
    <FormDialog
      title={t("personal.editTokenTitle")}
      onClose={onClose}
      onSubmit={submit}
      submitting={submitting}
      submitDisabled={!form.name.trim()}
      submitLabel={t("personal.saveToken")}
      submittingLabel={t("personal.saving")}
      cancelLabel={t("personal.cancel")}
      footerClassName="flex justify-end gap-2.5 pt-4 border-t border-border"
    >
      <div className="text-xs text-muted-foreground rounded-xl bg-well p-3.5 border border-border leading-relaxed">
        {t("personal.editTokenHint")}
      </div>
      <Field label={t("personal.tokenNameLabel")} hint={t("personal.tokenNameHint")}>
        <Input
          value={form.name}
          onChange={(e) => setField("name", e.target.value)}
          placeholder={t("personal.tokenNamePlaceholder")}
          required
          autoFocus
        />
      </Field>
      <Field label={t("personal.tokenRoleLabel")} hint={t("personal.tokenRoleHint")}>
        <Select
          value={form.role}
          onValueChange={(v) => setField("role", v as typeof form.role)}
          options={mintable.map((r) => ({ value: r, label: t(MINT_ROLE_LABEL[r]) }))}
        />
      </Field>
      <Field label={t("personal.tokenExpiryLabel")} hint={t("personal.tokenExpiryHint")}>
        <Select
          value={form.expiryOption}
          onValueChange={(v) => setField("expiryOption", v)}
          options={[
            { value: "keep", label: t("personal.expiryKeep") },
            { value: "0", label: t("personal.expiryNever") },
            { value: "7", label: t("personal.expiry7Days") },
            { value: "30", label: t("personal.expiry30Days") },
            { value: "90", label: t("personal.expiry90Days") },
            { value: "365", label: t("personal.expiry365Days") },
          ]}
        />
      </Field>
      <Field label={t("personal.tokenRemarksLabel")} hint={t("personal.tokenRemarksHint")}>
        <Input
          className="text-sm"
          value={form.note}
          onChange={(e) => setField("note", e.target.value)}
          placeholder={t("personal.tokenRemarksPlaceholder")}
        />
      </Field>
    </FormDialog>
  );
}
