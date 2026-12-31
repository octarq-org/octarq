import { createContext, useContext, useCallback, useEffect, useState, ReactNode, CSSProperties } from "react";
import { pluginURL } from "../data/request";

const FALLBACK = "octarq";
const Ctx = createContext<string>(FALLBACK);

const RefreshCtx = createContext<() => void>(() => {});

export function BrandProvider({
  name,
  onRefresh,
  children,
}: {
  name: string;
  onRefresh?: () => void;
  children: ReactNode;
}) {
  return (
    <Ctx.Provider value={name || FALLBACK}>
      <RefreshCtx.Provider value={onRefresh ?? (() => {})}>{children}</RefreshCtx.Provider>
    </Ctx.Provider>
  );
}

export function useBrandRefresh(): () => void {
  return useContext(RefreshCtx);
}

export interface WorkspaceBrand {
  appName: string;
  logoUrl: string;
  brandColor: string;
  brandColor2: string;
}

export const EMPTY_WORKSPACE_BRAND: WorkspaceBrand = {
  appName: FALLBACK,
  logoUrl: "",
  brandColor: "",
  brandColor2: "",
};

const HEX_COLOR = /^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i;

function textField(record: Record<string, unknown>, key: string): string {
  const value = record[key];
  return typeof value === "string" ? value : "";
}

export function brandAccentStyle(brand: Pick<WorkspaceBrand, "brandColor" | "brandColor2">): CSSProperties {
  const style: Record<string, string> = {};
  const color = brand.brandColor.trim().toLowerCase();
  if (HEX_COLOR.test(color)) {
    style["--primary"] = color;
    const second = brand.brandColor2.trim().toLowerCase();
    style["--accent-violet"] = HEX_COLOR.test(second) ? second : color;
  }
  return style as CSSProperties;
}

export interface WorkspaceBrandState {
  brand: WorkspaceBrand;
  loading: boolean;
  error: string | null;
  refresh: () => void;
}

export function useWorkspaceBrand(): WorkspaceBrandState {
  const [brand, setBrand] = useState<WorkspaceBrand>(EMPTY_WORKSPACE_BRAND);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [revision, setRevision] = useState(0);
  const refresh = useCallback(() => setRevision((value) => value + 1), []);
  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError(null);
    fetch(pluginURL("/api/auth/config"), { credentials: "include", signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error(`HTTP ${response.status}`);
        const payload: unknown = await response.json();
        if (!payload || typeof payload !== "object" || Array.isArray(payload)) throw new Error("invalid brand response");
        const record = payload as Record<string, unknown>;
        setBrand({
          appName: textField(record, "appName") || FALLBACK,
          logoUrl: textField(record, "logoUrl"),
          brandColor: textField(record, "brandColor"),
          brandColor2: textField(record, "brandColor2"),
        });
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) return;
        setBrand(EMPTY_WORKSPACE_BRAND);
        setError(err instanceof Error ? err.message : "brand request failed");
        setLoading(false);
      });
    return () => controller.abort();
  }, [revision]);
  return { brand, loading, error, refresh };
}

export function useAppName(): string {
  return useContext(Ctx);
}

export function brandInitial(name: string): string {
  return (name.trim()[0] || "O").toUpperCase();
}

export const ARCH_PATH =
  "M10,26 C10,13.8 19.8,4 32,4 C44.2,4 54,13.8 54,26 V56 H42 V28 C42,23.6 37.6,20 32,20 C26.4,20 22,23.6 22,28 V56 H10 V26 Z M26,33 H38 V46 H26 V33 Z";

export function OctarqMark({ className = "" }: { className?: string }) {
  return (
    <svg viewBox="0 0 64 64" fill="currentColor" aria-hidden="true" className={className}>
      <path fillRule="evenodd" clipRule="evenodd" d={ARCH_PATH} />
    </svg>
  );
}

export type BrandGlyphSize = "sm" | "md" | "lg";

const BOX: Record<BrandGlyphSize, string> = {
  sm: "h-9 w-9",
  md: "h-10 w-10",
  lg: "h-12 w-12",
};

const TEXT: Record<BrandGlyphSize, string> = {
  sm: "text-sm",
  md: "text-base",
  lg: "text-xl",
};

const GLYPH: Record<BrandGlyphSize, string> = {
  sm: "h-[22px] w-[22px]",
  md: "h-6 w-6",
  lg: "h-[30px] w-[30px]",
};

export interface BrandGlyphProps {
  appName: string;
  logoUrl?: string | null;
  size?: BrandGlyphSize;
  className?: string;
  style?: CSSProperties;
}

export function BrandGlyph({
  appName,
  logoUrl,
  size = "sm",
  className = "",
  style,
}: BrandGlyphProps) {
  const box = BOX[size];

  if (logoUrl) {
    return (
      <img
        src={logoUrl}
        alt={appName || FALLBACK}
        className={`${box} rounded-xl object-contain ${className}`}
        style={style}
      />
    );
  }

  const isOctarq = (appName || "").trim().toLowerCase() === FALLBACK;

  return (
    <div
      className={`${box} brand-gradient flex items-center justify-center rounded-lg ${className}`}
      style={style}
    >
      {isOctarq ? (
        <OctarqMark className={`${GLYPH[size]} text-white`} />
      ) : (
        <span className={`font-display ${TEXT[size]} font-extrabold text-white`}>
          {brandInitial(appName)}
        </span>
      )}
    </div>
  );
}

