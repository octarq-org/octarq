package app

import (
	"context"
	"testing"

	"github.com/octarq-org/octarq/server/internal/notification"
	"github.com/octarq-org/octarq/server/plugin"
)

func TestPublishedServicesResolveAsTheirContracts(t *testing.T) {
	a := bootApp(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := a.Run(ctx); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if _, ok := plugin.LookupServiceAs[plugin.CronService](a.services.Lookup, plugin.ServiceCron); !ok {
		t.Errorf("%s did not resolve as plugin.CronService", plugin.ServiceCron)
	}
	if _, ok := plugin.LookupServiceAs[plugin.StorageService](a.services.Lookup, plugin.ServiceStorage); !ok {
		t.Errorf("%s did not resolve as plugin.StorageService", plugin.ServiceStorage)
	}
	if _, ok := plugin.LookupServiceAs[plugin.ExportSignedURLFunc](a.services.Lookup, plugin.ServiceExportSignedURL); !ok {
		t.Errorf("%s did not resolve as plugin.ExportSignedURLFunc", plugin.ServiceExportSignedURL)
	}
	if _, ok := plugin.LookupServiceAs[*notification.Router](a.services.Lookup, plugin.ServiceNotificationRouter); !ok {
		t.Errorf("%s did not resolve as *notification.Router", plugin.ServiceNotificationRouter)
	}
}
