package api

import "testing"

func TestRateLimitsComeFromConfig(t *testing.T) {
	h, _, _ := newTestHandlerRaw(t)

	if got, got2 := h.RateLimits(); got != defaultAuthRPM || got2 != defaultAPIRPM {
		t.Errorf("default RateLimits() = (%d, %d)", got, got2)
	}

	t.Setenv("OCTARQ_RATELIMIT_AUTH_RPM", "77")
	t.Setenv("OCTARQ_RATELIMIT_API_RPM", "88")
	if got, got2 := h.RateLimits(); got != defaultAuthRPM || got2 != defaultAPIRPM {
		t.Errorf("env RateLimits() = (%d, %d), want the config defaults: env must not override config", got, got2)
	}

	h.cfg.RateLimitAuthRPM = 77
	h.cfg.RateLimitAPIRPM = 88
	if got, got2 := h.RateLimits(); got != 77 || got2 != 88 {
		t.Errorf("config RateLimits() = (%d, %d), want (77, 88)", got, got2)
	}
}
