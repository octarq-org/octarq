import { Link } from "react-router-dom";
import { AlertCircle } from "lucide-react";
import {
  Button,
  Field,
  buttonVariants,
  Input,
  Select,
  openIntegrationConfig,
  useNotificationChannelForm,
  useTranslation,
} from "@octarq/plugin-sdk";
import { useCommunicationIntegrations } from "./useCommunicationIntegrations";

export default function TelegramForm() {
  const { t } = useTranslation();
  const { config, updateConfig } = useNotificationChannelForm();
  const { integrations, loading, reload } = useCommunicationIntegrations("telegram", ["botToken"]);

  const handleAddIntegration = async () => {
    const res = await openIntegrationConfig({
      category: "communication",
      provider: "telegram",
      mode: "create",
    });
    if (res.saved) {
      await reload(res.itemId);
      if (res.itemId) {
        updateConfig("integrationId", res.itemId);
      }
    }
  };

  if (loading) {
    return (
      <div className="py-4 text-center text-xs text-muted-foreground">
        {t("settings.loadingLower", "loading…")}
      </div>
    );
  }

  if (integrations.length === 0) {
    return (
      <div className="rounded-lg border border-warning-border bg-warning-bg p-4 text-xs text-foreground space-y-3">
        <div className="flex items-start gap-2.5">
          <AlertCircle className="h-4 w-4 text-warning-fg shrink-0 mt-0.5" />
          <div className="space-y-1">
            <p className="font-semibold text-foreground">
              {t("settings.noTelegramIntegrationTitle", "No Telegram integration found")}
            </p>
            <p className="text-muted-foreground">
              {t("settings.noTelegramIntegration", "No Telegram integration found in workspace. Add credentials in Integrations Hub first.")}
            </p>
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button type="button" variant="primary" size="sm" onClick={() => void handleAddIntegration()}>
            {t("settings.addTelegramIntegration", "Add Telegram integration")}
          </Button>
          <Link
            to="/settings/integrations?category=communication"
            className={buttonVariants({ variant: "outline", size: "sm" })}
          >
            {t("settings.openIntegrationsHub", "Integrations Hub")} →
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <Field label={t("settings.selectIntegration", "Select Telegram integration")}>
        <Select
          value={config.integrationId ? String(config.integrationId) : ""}
          onValueChange={(val: string) => {
            const id = Number(val);
            if (id) {
              updateConfig("integrationId", id);
            }
          }}
          options={[
            { value: "", label: "-- " + t("settings.selectIntegration", "Select Telegram integration") + " --" },
            ...integrations.map((i) => ({ value: String(i.id), label: `${i.name} (Telegram)` })),
          ]}
        />
      </Field>

      <div className="flex flex-wrap items-center gap-2">
        <Button type="button" variant="primary" size="sm" onClick={() => void handleAddIntegration()}>
          {t("settings.addTelegramIntegration", "Add Telegram integration")}
        </Button>
        <Link
          to="/settings/integrations?category=communication"
          className={buttonVariants({ variant: "ghost", size: "sm" })}
        >
          {t("settings.openIntegrationsHub", "Integrations Hub")} →
        </Link>
      </div>

      <Field label={t("settings.telegramChatId")} hint={t("settings.telegramChatIdHint")}>
        <Input
          className="font-mono text-xs"
          value={config.chatId || ""}
          onChange={(e: any) => updateConfig("chatId", e.target.value)}
          required
        />
      </Field>
    </div>
  );
}
