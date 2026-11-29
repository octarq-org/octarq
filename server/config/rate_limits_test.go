package config

import "testing"

func TestRateLimitsDefaultToTheProductionValues(t *testing.T) {
	loginEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RateLimitAuthRPM != DefaultAuthRPM || cfg.RateLimitAPIRPM != DefaultAPIRPM {
		t.Fatalf("rate limits = (%d, %d), want (%d, %d)", cfg.RateLimitAuthRPM, cfg.RateLimitAPIRPM, DefaultAuthRPM, DefaultAPIRPM)
	}
}

func TestRateLimitsReadTheEnvironment(t *testing.T) {
	loginEnv(t)
	t.Setenv("OCTARQ_RATELIMIT_AUTH_RPM", "77")
	t.Setenv("OCTARQ_RATELIMIT_API_RPM", "88")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RateLimitAuthRPM != 77 || cfg.RateLimitAPIRPM != 88 {
		t.Fatalf("rate limits = (%d, %d), want (77, 88)", cfg.RateLimitAuthRPM, cfg.RateLimitAPIRPM)
	}
}

func TestRateLimitsRefuseAValueTheyCannotRead(t *testing.T) {
	for _, tc := range []struct{ key, value string }{
		{"OCTARQ_RATELIMIT_AUTH_RPM", "0"},
		{"OCTARQ_RATELIMIT_AUTH_RPM", "ten"},
		{"OCTARQ_RATELIMIT_API_RPM", "-3"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			loginEnv(t)
			t.Setenv(tc.key, tc.value)

			if _, err := Load(); err == nil {
				t.Fatalf("Load accepted %s=%q", tc.key, tc.value)
			}
		})
	}
}
