import { Field, Input, Switch, PageShell, PageSection, PageRows, PageRow, PageCard, Separator, Button, confirmDialog, toast, ExtensionSlot } from "@octarq/plugin-sdk";
import { ReactNode, useEffect, useState } from "react";
import { api } from "../../api";
import { Mail, ChevronDown, Check } from "lucide-react";
import { useTranslation } from "../../i18n";
import { useInstanceSettings } from "./shared";
import { oauthCallbackPath } from "../../shell/oauthRoutes";
import { GithubGlyph, GoogleGlyph } from "../../shell/oauthGlyphs";

function ProviderRow({
  icon,
  name,
  description,
  enabled,
  builtin,
  children,
}: {
  icon: ReactNode;
  name: string;
  description: string;
  enabled: boolean;
  builtin?: boolean;
  children?: ReactNode;
}) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const expandable = !builtin && !!children;
  return (
    <div className="border-b border-border last:border-b-0">
      <button
        type="button"
        onClick={() => expandable && setOpen((o) => !o)}
        className={`flex w-full items-center gap-3 px-4 py-3.5 text-left transition-colors ${expandable ? "hover:bg-surface-hover" : "cursor-default"}`}
        aria-expanded={expandable ? open : undefined}
      >
        <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border bg-card">{icon}</span>
        <span className="min-w-0 flex-1">
          <span className="block text-sm font-medium text-foreground">{name}</span>
          <span className="block truncate text-xs text-muted-foreground">{description}</span>
        </span>
        <span
          className={`shrink-0 rounded-full px-2 py-0.5 text-[11px] font-medium ${
            enabled
              ? "bg-success-fg/10 text-success-fg"
              : "bg-muted text-muted-foreground"
          }`}
        >
          {enabled ? t("settings.providerEnabled") : t("settings.providerDisabled")}
        </span>
        {expandable && (
          <ChevronDown className={`h-4 w-4 shrink-0 text-muted-foreground transition-transform ${open ? "rotate-180" : ""}`} />
        )}
      </button>
      {expandable && open && <div className="space-y-3 border-t border-border bg-well px-4 py-4">{children}</div>}
    </div>
  );
}

export function AuthenticationSettings() {
  const { t } = useTranslation();
  const { s: settings, reload } = useInstanceSettings();

  const [allowReg, setAllowReg] = useState(true);
  const [requireVerify, setRequireVerify] = useState(false);
  const [googleId, setGoogleId] = useState("");
  const [googleSecret, setGoogleSecret] = useState("");
  const [githubId, setGithubId] = useState("");
  const [githubSecret, setGithubSecret] = useState("");
  const [saving, setSaving] = useState<"" | "google" | "github">("");

  useEffect(() => {
    if (settings) {
      setAllowReg(settings.allowRegistration);
      setRequireVerify(!!settings.requireEmailVerification);
      setGoogleId(settings.googleClientId || "");
      setGithubId(settings.githubClientId || "");
    }
  }, [settings]);

  async function toggleRegistration(next: boolean) {
    setAllowReg(next);
    try {
      await api.updateInstanceSettings({ allowRegistration: next });
      toast.success(t("settings.saved"));
      reload();
    } catch (err: any) {
      setAllowReg(!next);
      toast.error(err?.message || t("settings.saveFailed", "Failed to save settings"));
    }
  }

  async function toggleRequireVerification(next: boolean) {
    setRequireVerify(next);
    try {
      await api.updateInstanceSettings({ requireEmailVerification: next });
      toast.success(t("settings.saved"));
      reload();
    } catch (err: any) {
      setRequireVerify(!next);
      toast.error(err?.message || t("settings.saveFailed", "Failed to save settings"));
    }
  }

  async function saveProvider(which: "google" | "github", body: Record<string, string>) {
    setSaving(which);
    try {
      await api.updateInstanceSettings(body);
      if (which === "google") setGoogleSecret("");
      else setGithubSecret("");
      toast.success(t("settings.saved"));
      reload();
    } catch (err: any) {
      toast.error(err?.message || t("settings.saveFailed", "Failed to save settings"));
    } finally {
      setSaving("");
    }
  }

  async function clearSecret(field: "googleClientSecret" | "githubClientSecret", confirmKey: string) {
    if (!(await confirmDialog(t(confirmKey)))) return;
    try {
      await api.updateInstanceSettings({ [field]: "" } as Record<string, string>);
      toast.success(t("settings.saved"));
      reload();
    } catch (err: any) {
      toast.error(err?.message || t("settings.saveFailed", "Failed to save settings"));
    }
  }

  if (!settings) {
    return (
      <div className="flex h-32 items-center justify-center text-sm text-muted-foreground">
        {t("settings.loadingInstanceSettings")}
      </div>
    );
  }

  const origin = typeof window !== "undefined" ? window.location.origin : "";
  const googleEnabled = !!settings.googleClientId && !!settings.googleClientSecretSet;
  const githubEnabled = !!settings.githubClientId && !!settings.githubClientSecretSet;

  const CallbackField = ({ provider }: { provider: string }) => (
    <Field label={t("settings.callbackUrl")} hint={t("settings.callbackUrlHint")}>
      <Input readOnly className="cursor-text bg-well font-mono text-xs text-foreground" value={`${origin}${oauthCallbackPath(provider)}`} />
    </Field>
  );

  return (
    <PageShell
      title={t("settings.authTitle")}
      description={t("settings.authDesc")}
    >
      <PageSection>
        <PageRows className="mt-0">
          <PageRow
            title={t("settings.allowPublicSignup")}
            description={t("settings.allowPublicSignupDesc")}
          >
            <Switch checked={allowReg} onCheckedChange={toggleRegistration} aria-label={t("settings.allowPublicSignup")} />
          </PageRow>
          <Separator />
          <PageRow
            title={t("settings.requireEmailVerification")}
            description={t("settings.requireEmailVerificationDesc")}
          >
            <Switch checked={requireVerify} onCheckedChange={toggleRequireVerification} aria-label={t("settings.requireEmailVerification")} />
          </PageRow>
        </PageRows>
      </PageSection>

      <PageSection title={t("settings.authProviders")}>
        <PageCard className="mt-0 overflow-hidden p-0">
          <ProviderRow
            icon={<Mail className="h-4 w-4 text-accent-fg" strokeWidth={1.75} />}
            name={t("settings.providerEmail")}
            description={t("settings.providerEmailDesc")}
            enabled
            builtin
          />

          <ProviderRow
            icon={<GoogleGlyph className="h-4 w-4" />}
            name="Google"
            description={t("settings.providerGoogleDesc")}
            enabled={googleEnabled}
          >
            <Field label={t("settings.googleClientId")}>
              <Input className="text-xs" value={googleId} onChange={(e) => setGoogleId(e.target.value)} placeholder="*.apps.googleusercontent.com" />
            </Field>
            <Field label={t("settings.googleClientSecret")}>
              <div className="flex gap-2">
                <Input
                  className="font-mono text-xs"
                  type="password"
                  value={googleSecret}
                  onChange={(e) => setGoogleSecret(e.target.value)}
                  placeholder={settings.googleClientSecretSet ? t("settings.secretSet") : t("settings.secretValue")}
                />
                {settings.googleClientSecretSet && (
                  <Button variant="danger" onClick={() => clearSecret("googleClientSecret", "settings.clearGoogleSecret")} className="px-2.5 py-1 text-xs">
                    {t("settings.clear")}
                  </Button>
                )}
              </div>
            </Field>
            <CallbackField provider="google" />
            <div className="flex items-center gap-3 pt-1">
              <Button
                variant="primary"
                disabled={saving === "google"}
                onClick={() => {
                  const body: Record<string, string> = { googleClientId: googleId.trim() };
                  if (googleSecret.trim()) body.googleClientSecret = googleSecret.trim();
                  saveProvider("google", body);
                }}
              >
                {saving === "google" ? t("settings.savingDots") : t("settings.save")}
              </Button>
            </div>
          </ProviderRow>

          <ProviderRow
            icon={<GithubGlyph className="h-4 w-4 text-foreground" />}
            name="GitHub"
            description={t("settings.providerGithubDesc")}
            enabled={githubEnabled}
          >
            <Field label={t("settings.githubClientId")}>
              <Input className="text-xs" value={githubId} onChange={(e) => setGithubId(e.target.value)} placeholder="Ov23li…" />
            </Field>
            <Field label={t("settings.githubClientSecret")}>
              <div className="flex gap-2">
                <Input
                  className="font-mono text-xs"
                  type="password"
                  value={githubSecret}
                  onChange={(e) => setGithubSecret(e.target.value)}
                  placeholder={settings.githubClientSecretSet ? t("settings.secretSet") : t("settings.secretValue")}
                />
                {settings.githubClientSecretSet && (
                  <Button variant="danger" onClick={() => clearSecret("githubClientSecret", "settings.clearGithubSecret")} className="px-2.5 py-1 text-xs">
                    {t("settings.clear")}
                  </Button>
                )}
              </div>
            </Field>
            <CallbackField provider="github" />
            <div className="flex items-center gap-3 pt-1">
              <Button
                variant="primary"
                disabled={saving === "github"}
                onClick={() => {
                  const body: Record<string, string> = { githubClientId: githubId.trim() };
                  if (githubSecret.trim()) body.githubClientSecret = githubSecret.trim();
                  saveProvider("github", body);
                }}
              >
                {saving === "github" ? t("settings.savingDots") : t("settings.save")}
              </Button>
            </div>
          </ProviderRow>

          <ExtensionSlot name="settings-auth" />
        </PageCard>
      </PageSection>
    </PageShell>
  );
}
