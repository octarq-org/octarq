package app

import (
	"context"
	"log/slog"

	"net/http"

	"github.com/octarq-org/octarq/server/internal/api"
	"github.com/octarq-org/octarq/server/internal/cache"
	"github.com/octarq-org/octarq/server/internal/notification"
	"github.com/octarq-org/octarq/server/plugin"
)

func (a *App) mountPlugins(
	pctx *plugin.Context,
	apiHandler *api.Handler,
	notifRouter *notification.Router,
	realMux muxSink,
	routes *routeRegistry,
	enabled func(*http.Request, string) (bool, bool),
	logMounted bool,
) {
	for _, p := range a.plugins {
		pctxCopy := *pctx
		pInfo := plugin.Describe(p)
		pName := p.Name()
		pctxCopy.Cache = cache.NewScoped(a.auth.Cache(), pName)
		pctxCopy.RegisterNotificationChannel = func(ch plugin.NotificationChannel) {
			if notifRouter != nil {
				if err := notifRouter.RegisterChannelWithDescriptor(ch, notification.Descriptor{
					Type:        ch.Name(),
					Title:       pInfo.Title,
					Description: pInfo.Description,
					Icon:        pInfo.Icon,
					PluginName:  pName,
				}); err != nil {
					slog.Warn("app: failed to register notification channel with descriptor", "plugin", pName, "error", err)
				}
			}
		}
		pctxCopy.RegisterNotifier = func(typ string, send func(ctx context.Context, cfgJSON, text string) error) {
			pctxCopy.RegisterNotificationChannel(notification.NewLegacyNotifierAdapter(typ, pInfo.Title, send))
		}
		thirdParty := pluginIsThirdParty(p)
		if thirdParty {
			pctxCopy.DB = nil
		}
		recorder := &recordingMux{real: realMux, routes: routes, plugin: pName, thirdParty: thirdParty}
		if plugin.FeatureIsCore(a.plugins, plugin.FeatureKey(p)) {
			pctxCopy.Huma = &recordingAPI{
				API:      apiHandler.Huma(),
				rAdapter: &recordingAdapter{Adapter: apiHandler.Huma().Adapter(), routes: routes, owner: pName},
			}
			p.Mount(recorder, &pctxCopy)
		} else {
			gatedAdapter := &gatedAdapter{
				Adapter:    apiHandler.Huma().Adapter(),
				plugin:     plugin.FeatureKey(p),
				enabled:    enabled,
				routes:     routes,
				owner:      pName,
				thirdParty: thirdParty,
			}
			pctxCopy.Huma = &gatedAPI{API: apiHandler.Huma(), gAdapter: gatedAdapter}
			p.Mount(&gatedMux{real: recorder, plugin: plugin.FeatureKey(p), enabled: enabled}, &pctxCopy)
		}
		if logMounted {
			slog.Info("plugin mounted", "name", p.Name())
		}
	}
}
