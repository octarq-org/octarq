import { GithubGlyph, GoogleGlyph } from "../oauthGlyphs";
import { oauthBeginPath } from "../oauthRoutes";
import { useTranslation } from "../../i18n";

export interface LoginOAuthSectionProps {
  oauthConfig: { googleEnabled: boolean; githubEnabled: boolean } | null;
}

export function LoginOAuthSection({ oauthConfig }: LoginOAuthSectionProps) {
  const { t } = useTranslation();

  if (!oauthConfig || (!oauthConfig.googleEnabled && !oauthConfig.githubEnabled)) {
    return null;
  }

  return (
    <div className="mt-6 space-y-3">
      <div className="flex items-center gap-2 text-xs text-muted-foreground">
        <span className="h-px flex-1 bg-border" />
        <span>{t("app.orContinueWith")}</span>
        <span className="h-px flex-1 bg-border" />
      </div>
      <div className="grid grid-cols-1 gap-2">
        {oauthConfig.googleEnabled && (
          <a
            href={oauthBeginPath("google")}
            className="flex items-center justify-center gap-2 rounded-xl border border-border px-3 py-2.5 text-sm text-muted-foreground hover:bg-surface-hover transition-colors font-medium"
          >
            <GoogleGlyph className="h-4 w-4" />
            <span>Google</span>
          </a>
        )}
        {oauthConfig.githubEnabled && (
          <a
            href={oauthBeginPath("github")}
            className="flex items-center justify-center gap-2 rounded-xl border border-border px-3 py-2.5 text-sm text-muted-foreground hover:bg-surface-hover transition-colors font-medium"
          >
            <GithubGlyph className="h-4 w-4" />
            <span>GitHub</span>
          </a>
        )}
      </div>
    </div>
  );
}
