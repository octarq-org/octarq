import type { InstanceSettings } from "../api/types";

export function makeInstanceSettings(overrides: Partial<InstanceSettings> = {}): InstanceSettings {
  return {
    googleClientId: "",
    googleClientSecretSet: false,
    githubClientId: "",
    githubClientSecretSet: false,
    dataRetentionDays: 90,
    allowRegistration: true,
    requireEmailVerification: false,
    appName: "Octarq Core",
    baseDomain: "octarq.io",
    sharedHosts: "go.octarq.io",
    metricsTokenSet: false,
    ratelimitAuthRpm: 60,
    ratelimitApiRpm: 600,
    publicCorsOrigins: "https://example.com",
    ...overrides,
  };
}
