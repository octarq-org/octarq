import { Link } from "react-router-dom";
import { AlertCircle } from "lucide-react";
import {
  Button,
  Field,
  Select,
  buttonVariants,
  openIntegrationConfig,
  useNotificationChannelForm,
  useTranslation,
} from "@octarq/plugin-sdk";
import { useCommunicationIntegrations } from "./useCommunicationIntegrations";

export default function SlackForm() {
  const { t } = useTranslation();
  const { config, updateConfig } = useNotificationChannelForm();
  const { integrations, loading, reload } = useCommunicationIntegrations("slack", ["webhookUrl", "webhookUrlSet"]);

  const handleIntegrationSelect = (val: string) => {
    const id = Number(val);
    if (id) {
      updateConfig("integrationId", id);
    }
  };

  const handleAddIntegration = async () => {
    const res = await openIntegrationConfig({
      category: "communication",
      provider: "slack",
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
              {t("settings.noSlackIntegrationTitle", "No Slack integration found")}
            </p>
            <p className="text-muted-foreground">
              {t("settings.noSlackIntegration", "No Slack integration found in workspace. Add credentials in Integrations Hub first.")}
            </p>
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button type="button" variant="primary" size="sm" onClick={() => void handleAddIntegration()}>
            {t("settings.addSlackIntegration", "Add Slack integration")}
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

  const integrationOptions = [
    { value: "", label: "-- " + t("settings.selectIntegration", "Select Slack Integration") + " --" },
    ...integrations.map((item) => ({
      value: String(item.id),
      label: item.name ? `${item.name} (Slack)` : `Slack #${item.id}`,
    })),
  ];

  return (
    <div className="space-y-4">
      <Field
        label={t("settings.slackIntegrationLabel", "Workspace Integration")}
        hint={t("settings.slackIntegrationHint", "Pick a configured communication provider.")}
      >
        <Select
          value={config?.integrationId ? String(config.integrationId) : ""}
          onValueChange={handleIntegrationSelect}
          options={integrationOptions}
        />
      </Field>
      <div className="flex flex-wrap items-center gap-2">
        <Button type="button" variant="primary" size="sm" onClick={() => void handleAddIntegration()}>
          {t("settings.addSlackIntegration", "Add Slack integration")}
        </Button>
        <Link
          to="/settings/integrations?category=communication"
          className={buttonVariants({ variant: "ghost", size: "sm" })}
        >
          {t("settings.openIntegrationsHub", "Integrations Hub")} →
        </Link>
      </div>
    </div>
  );
}
