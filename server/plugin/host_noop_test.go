package plugin_test

import (
	"encoding/json"
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
)

func TestEnsureHostCredentialLookupFailsClosed(t *testing.T) {
	h := plugin.EnsureHost(nil)
	assertHostFailsClosed(t, h)

	h.Events().PublishEvent(1, "test.event", nil)
	h.Events().RegisterWebhookEvent(plugin.WebhookEventDef{})
	h.Events().OnEvent(func(string, json.RawMessage) {})
}

func TestTestHostDefaultsAreFailClosed(t *testing.T) {
	assertHostFailsClosed(t, &plugin.TestHost{})
}
