import { NavLink } from "react-router-dom";
import { Menu } from "@base-ui/react/menu";
import {
  BookOpen,
  CheckIcon,
  ExternalLink,
  Globe,
  Info,
  LogOut,
  MessageCircle,
  Moon,
  Sun,
  User,
} from "lucide-react";
import { cn } from "@octarq/plugin-sdk";
import { LANGS, useTranslation } from "../i18n";
import { toggleTheme, useTheme } from "../theme";
import { MENU_ITEM, MENU_POPUP } from "./menuStyles";
import { RESOURCES } from "./resources";
import { GithubGlyph } from "./oauthGlyphs";

export function AccountMenu({
  user,
  onNavigate,
  onLogout,
}: {
  user: string;
  onNavigate?: () => void;
  onLogout: () => void;
}) {
  const { t, lang, setLang } = useTranslation();
  const theme = useTheme();
  const userInitials = (user || "U").slice(0, 2).toUpperCase();

  return (
    <Menu.Root>
      <Menu.Trigger
        aria-label={t("topbar.account")}
        title={user || t("topbar.account")}
        className="flex h-9 w-9 cursor-pointer items-center justify-center rounded-md text-muted-foreground transition-colors duration-100 hover:bg-sidebar-accent/70 hover:text-sidebar-accent-foreground data-[popup-open]:bg-sidebar-accent data-[popup-open]:text-sidebar-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sidebar-ring pointer-coarse:h-11 pointer-coarse:w-11"
      >
        <span className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full brand-gradient text-[10px] font-semibold text-white">
          {userInitials}
        </span>
      </Menu.Trigger>
      <Menu.Portal>
        <Menu.Positioner side="right" align="end" sideOffset={8} className="z-50 outline-none">
          <Menu.Popup className={cn(MENU_POPUP, "w-60")}>
            <div className="flex items-center gap-2.5 px-2.5 py-2">
              <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full brand-gradient text-[11px] font-semibold text-white">
                {userInitials}
              </span>
              <span className="block min-w-0 truncate text-[13px] font-medium text-foreground">{user}</span>
            </div>
            <Menu.Separator className="my-1 h-px bg-border" />
            <Menu.Item render={<NavLink to="/settings/profile" />} onClick={onNavigate} className={cn(MENU_ITEM, "text-foreground")}>
              <User className="h-4 w-4" />
              {t("topbar.personalSettings")}
            </Menu.Item>
            <Menu.Item onClick={toggleTheme} className={cn(MENU_ITEM, "text-foreground")}>
              {theme === "dark" ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
              {theme === "dark" ? t("topbar.lightMode", "Light mode") : t("topbar.darkMode", "Dark mode")}
            </Menu.Item>
            <Menu.SubmenuRoot>
              <Menu.SubmenuTrigger className={cn(MENU_ITEM, "text-foreground")}>
                <Globe className="h-4 w-4" />
                <span className="flex-1">{t("common.language")}</span>
                <span className="text-[11px] uppercase text-muted-foreground">{lang}</span>
              </Menu.SubmenuTrigger>
              <Menu.Portal>
                <Menu.Positioner side="right" align="start" sideOffset={6} className="z-50 outline-none">
                  <Menu.Popup className={cn(MENU_POPUP, "w-40")}>
                    <Menu.RadioGroup value={lang} onValueChange={(v) => setLang(v as typeof lang)}>
                      {LANGS.map((l) => (
                        <Menu.RadioItem
                          key={l.code}
                          value={l.code}
                          closeOnClick={true}
                          className="flex cursor-pointer items-center justify-between rounded-md px-2.5 py-1.5 text-xs font-medium text-muted-foreground outline-none transition-colors data-[highlighted]:bg-surface-hover data-[highlighted]:text-foreground data-[checked]:bg-accent-soft data-[checked]:text-accent-fg"
                        >
                          <span>{l.label}</span>
                          {lang === l.code && <CheckIcon className="h-3.5 w-3.5" />}
                        </Menu.RadioItem>
                      ))}
                    </Menu.RadioGroup>
                  </Menu.Popup>
                </Menu.Positioner>
              </Menu.Portal>
            </Menu.SubmenuRoot>
            <Menu.Separator className="my-1 h-px bg-border" />
            <Menu.Item render={<a href={RESOURCES.docs} target="_blank" rel="noreferrer" />} className={MENU_ITEM}>
              <BookOpen className="h-4 w-4" strokeWidth={1.75} />
              <span className="flex-1">{t("footer.docs", "Developer Docs")}</span>
              <ExternalLink className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            </Menu.Item>
            <Menu.Item render={<a href={RESOURCES.github} target="_blank" rel="noreferrer" />} className={MENU_ITEM}>
              <GithubGlyph className="h-4 w-4" />
              <span className="flex-1">{t("footer.github", "GitHub")}</span>
              <ExternalLink className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            </Menu.Item>
            <Menu.Item render={<a href={RESOURCES.about} target="_blank" rel="noreferrer" />} className={MENU_ITEM}>
              <Info className="h-4 w-4" strokeWidth={1.75} />
              <span className="flex-1">{t("footer.about", "Website")}</span>
              <ExternalLink className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            </Menu.Item>
            <Menu.Item render={<a href={RESOURCES.contact} target="_blank" rel="noreferrer" />} className={MENU_ITEM}>
              <MessageCircle className="h-4 w-4" strokeWidth={1.75} />
              <span className="flex-1">{t("footer.contact", "Contact")}</span>
              <ExternalLink className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            </Menu.Item>
            <Menu.Separator className="my-1 h-px bg-border" />
            <Menu.Item
              onClick={onLogout}
              className="flex w-full cursor-pointer items-center gap-2.5 rounded-md px-2.5 py-1.5 text-left text-[13px] text-danger-fg outline-none transition-colors data-[highlighted]:bg-danger-bg data-[highlighted]:text-danger-fg"
            >
              <LogOut className="h-4 w-4" />
              {t("common.signOut")}
            </Menu.Item>
          </Menu.Popup>
        </Menu.Positioner>
      </Menu.Portal>
    </Menu.Root>
  );
}
