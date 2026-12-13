package plugin

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestAgentError_FormatAndUnwrap(t *testing.T) {
	ae := NewAgentError(
		409,
		"SLUG_ALREADY_EXISTS",
		"The slug is already in use.",
		"Please specify a different slug or omit the field.",
		false,
	)

	if ae.HTTPCode != 409 || ae.Code != "SLUG_ALREADY_EXISTS" {
		t.Errorf("expected HTTPCode 409 and Code SLUG_ALREADY_EXISTS, got %d and %s", ae.HTTPCode, ae.Code)
	}

	aeNoGuidance := NewAgentError(400, "BAD_REQUEST", "Bad request occurred", "", false)
	aeMsgOnly := &AgentError{Message: "Only message"}
	var nilErr *AgentError
	for _, tc := range []struct {
		name string
		err  *AgentError
		want string
	}{
		{"full", ae, "[SLUG_ALREADY_EXISTS] The slug is already in use. (Agent Guidance: Please specify a different slug or omit the field.)"},
		{"no guidance", aeNoGuidance, "[BAD_REQUEST] Bad request occurred"},
		{"message only", aeMsgOnly, "Only message"},
		{"nil receiver", nilErr, ""},
	} {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("%s: Error() = %q, want %q", tc.name, got, tc.want)
		}
	}

	wrapped := fmt.Errorf("outer wrap: %w", ae)
	unwrapped, ok := AsAgentError(wrapped)
	if !ok || unwrapped == nil {
		t.Fatalf("expected AsAgentError to succeed on wrapped error")
		return
	}
	if unwrapped.Code != "SLUG_ALREADY_EXISTS" {
		t.Errorf("expected unwrapped Code SLUG_ALREADY_EXISTS, got %s", unwrapped.Code)
	}

	mcpMsg := FormatMCPAgentError(wrapped)
	if mcpMsg == "" {
		t.Fatalf("expected formatted MCP error message")
	}
	if !testing.Short() {
		t.Logf("Formatted MCP Error:\n%s", mcpMsg)
	}
}

func TestAgentError_NilAndPlain(t *testing.T) {
	if _, ok := AsAgentError(nil); ok {
		t.Errorf("expected AsAgentError(nil) to be false")
	}
	plain := fmt.Errorf("standard error")
	if _, ok := AsAgentError(plain); ok {
		t.Errorf("expected AsAgentError(plain) to be false")
	}
	if FormatMCPAgentError(plain) != "standard error" {
		t.Errorf("expected standard error text, got %s", FormatMCPAgentError(plain))
	}
	if FormatMCPAgentError(nil) != "" {
		t.Errorf("expected empty string for nil error")
	}
}

func TestAgentError_ToProblem(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ae       *AgentError
		instance string
		want     Problem
	}{
		{
			name:     "409",
			ae:       NewAgentError(409, "SLUG_EXISTS", "The slug is already in use.", "Please specify a different slug or omit the field.", false),
			instance: "/api/links/my-slug",
			want:     Problem{Type: "/api/links/my-slug", Title: "SLUG_EXISTS", Detail: "The slug is already in use.", Status: 409, Code: "SLUG_EXISTS", Guidance: "Please specify a different slug or omit the field."},
		},
		{
			name:     "429",
			ae:       NewAgentError(429, "RATE_LIMIT_EXCEEDED", "Too many requests received.", "Wait 60 seconds before retrying.", true),
			instance: "",
			want:     Problem{Type: "", Title: "RATE_LIMIT_EXCEEDED", Detail: "Too many requests received.", Status: 429, Code: "RATE_LIMIT_EXCEEDED", Guidance: "Wait 60 seconds before retrying.", Retryable: true},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prob := tc.ae.ToProblem(tc.instance)
			if prob == nil {
				t.Fatalf("expected non-nil Problem")
			}
			if *prob != tc.want {
				t.Errorf("Problem = %+v, want %+v", *prob, tc.want)
			}

			b, err := json.Marshal(prob)
			if err != nil {
				t.Fatalf("failed to marshal Problem: %v", err)
			}
			var round Problem
			if err := json.Unmarshal(b, &round); err != nil {
				t.Fatalf("failed to unmarshal Problem: %v", err)
			}
			if round != *prob {
				t.Errorf("unmarshaled problem mismatch: %+v != %+v", round, *prob)
			}
		})
	}

	var nilAE *AgentError
	if nilAE.ToProblem("instance") != nil {
		t.Errorf("expected nil Problem for nil AgentError")
	}
}

func TestAgentError_HTTPStatus(t *testing.T) {
	ae409 := NewAgentError(409, "SLUG_EXISTS", "Slug exists", "", false)
	ae429 := NewAgentError(429, "RATE_LIMIT_EXCEEDED", "Rate limited", "", true)
	var nilAE *AgentError
	for _, tc := range []struct {
		name string
		ae   *AgentError
		want int
	}{
		{"409", ae409, 409},
		{"429", ae429, 429},
		{"nil", nilAE, 0},
	} {
		if got := tc.ae.HTTPStatus(); got != tc.want {
			t.Errorf("%s: HTTPStatus() = %d, want %d", tc.name, got, tc.want)
		}
	}
}
