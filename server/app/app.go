package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/idempotency"
	"github.com/octarq-org/octarq/server/internal/api"
	"github.com/octarq-org/octarq/server/internal/auth"
	"github.com/octarq-org/octarq/server/internal/cron"
	"github.com/octarq-org/octarq/server/internal/crypto"
	"github.com/octarq-org/octarq/server/internal/endpoint"
	"github.com/octarq-org/octarq/server/internal/eventbus"
	"github.com/octarq-org/octarq/server/internal/geo"
	"github.com/octarq-org/octarq/server/internal/mcp"
	"github.com/octarq-org/octarq/server/internal/monitor"
	"github.com/octarq-org/octarq/server/internal/notification"
	"github.com/octarq-org/octarq/server/internal/queue"
	"github.com/octarq-org/octarq/server/internal/server"
	"github.com/octarq-org/octarq/server/origin"
	"github.com/octarq-org/octarq/server/pkg/telemetry"
	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/webembed"
	"gorm.io/gorm"
)

type App struct {
	cfg             *config.Config
	gdb             *gorm.DB
	cipher          *crypto.Cipher
	auth            *auth.Manager
	geo             *geo.Resolver
	plugins         []plugin.Plugin
	services        *plugin.Registry
	healthCollector atomic.Pointer[monitor.Collector]
	webFS           fs.FS
	telemetry       *telemetry.Telemetry
	mcpTierGate     plugin.TierGate
	httpTierGate    plugin.HTTPTierGate
}

type bootstrap struct {
	apiHandler     *api.Handler
	services       *plugin.Registry
	cronEngine     *cron.Engine
	endpointEngine *endpoint.Engine
	notifRouter    *notification.Router
	pctx           *plugin.Context
	routes         *routeRegistry
	enabled        func(*http.Request, string) (bool, bool)
	mux            *http.ServeMux
	eventMu        sync.Mutex
	deferredEvents []func(string, json.RawMessage)
}

type bootstrapMode struct {
	label               string
	httpMode            bool
	handleRoot          func(http.Handler)
	handleStatic        func(string, fs.FS)
	afterEndpointSource func(*bootstrap)
	afterMount          func(*bootstrap)
	flushEventsFirst    bool
}

func (a *App) HealthCollector() *monitor.Collector {
	return a.healthCollector.Load()
}

func (b *bootstrap) flushDeferredEvents() {
	dispatcher, ok := plugin.LookupServiceAs[plugin.EventDispatcher](b.services.Lookup, plugin.ServiceEventsDispatch)
	if !ok {
		return
	}
	b.eventMu.Lock()
	handlers := b.deferredEvents
	b.deferredEvents = nil
	b.eventMu.Unlock()
	for _, handler := range handlers {
		dispatcher(handler)
	}
}

func (a *App) bootstrap(ctx context.Context, mode bootstrapMode) (*bootstrap, error) {
	if err := a.prepareMigrationAndCipher(); err != nil {
		return nil, err
	}

	if mode.httpMode {
		auth.InitGothStore(a.cfg.SecretKey)
	}
	taskQueue, err := queue.New(a.cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("task queue: %w", err)
	}
	go func() {
		if err := taskQueue.Start(ctx); err != nil && mode.httpMode {
			slog.Error("queue start failed", "err", err)
		}
	}()
	apiHandler := api.New(a.cfg, a.gdb, a.cipher, a.auth, a.geo, taskQueue)
	if err := apiHandler.InitErr(); err != nil {
		return nil, fmt.Errorf("rate limiting is unavailable: %w", err)
	}
	apiHandler.SetPlugins(a.plugins)
	b := &bootstrap{apiHandler: apiHandler, mux: apiHandler.Routes()}
	a.installHTTPTierGate(apiHandler.Huma())
	a.installHTTPApprovalGate(apiHandler.Huma())
	services := plugin.NewRegistry()
	a.services = services
	b.services = services
	apiHandler.SetServiceLookup(services.Lookup)
	if apiHandler.Storage() != nil {
		services.Provide(plugin.ServiceStorage, plugin.StorageService(apiHandler.Storage()))
	}
	services.Provide(plugin.ServiceExportSignedURL, plugin.ExportSignedURLFunc(apiHandler.GenerateExportSignedURL))
	cronEngine := cron.New(a.cfg.RedisURL)
	cronEngine.SetStore(cronSettingsStore{db: a.gdb})
	apiHandler.SetCronService(cronEngine)
	services.Provide(plugin.ServiceCron, plugin.CronService(cronEngine))
	b.cronEngine = cronEngine
	b.endpointEngine = endpoint.NewEngine()
	notifRouter := notification.NewRouter(a.gdb)
	b.notifRouter = notifRouter
	if err := notifRouter.RegisterChannel(notification.NewEmailChannel(a.gdb, func(ctx context.Context, orgID uint, to, subject, htmlBody, textBody string) error {
		return a.sendMail(orgID, to, subject, htmlBody, textBody)
	})); err != nil {
		slog.Warn("app: failed to register email notification channel in "+mode.label+" mode", "error", err)
	}
	notification.SetDefaultRouter(notifRouter)
	b.pctx = a.buildPluginContext(pluginContextParams{
		apiHandler:      apiHandler,
		gdb:             a.gdb,
		cipher:          a.cipher,
		auth:            a.auth,
		notifRouter:     notifRouter,
		services:        services,
		trustProxy:      a.cfg.TrustProxy,
		geo:             a.geo,
		endpointEngine:  b.endpointEngine,
		taskQueue:       taskQueue,
		cronEngine:      cronEngine,
		loginByEmail:    a.loginByEmail,
		loginByIdentity: a.loginByIdentity,
		onEventMu:       &b.eventMu,
		deferredEvents:  &b.deferredEvents,
		handleRoot:      mode.handleRoot,
		handleStatic:    mode.handleStatic,
		httpMode:        mode.httpMode,
		plugins:         a.plugins,
	})
	apiHandler.SetEndpointSource(b.endpointEngine)
	if mode.afterEndpointSource != nil {
		mode.afterEndpointSource(b)
	}
	services.Provide(idempotency.ServiceName, idempotency.New(a.gdb).Middleware(func(r *http.Request) uint {
		return a.auth.OrgID(r)
	}))
	services.Provide(plugin.ServiceNotificationRouter, notifRouter)
	unscoped, err := newUnscopedMatcher(a.plugins)
	if err != nil {
		return nil, err
	}
	b.enabled = a.pluginGate(apiHandler, unscoped)
	b.routes = newRouteRegistry()
	a.mountPlugins(b.pctx, apiHandler, notifRouter, b.mux, b.routes, b.enabled, mode.httpMode)
	if mode.afterMount != nil {
		mode.afterMount(b)
	}
	if err := preflightUnscopedClaims(a.plugins, b.routes); err != nil {
		return nil, err
	}
	if err := b.routes.Err(); err != nil {
		return nil, err
	}
	if err := services.Err(); err != nil {
		return nil, err
	}
	if vs, ok := plugin.LookupServiceAs[plugin.VaultService](services.Lookup, plugin.ServiceVault); ok {
		eventbus.SetVaultService(vs)
		notifRouter.SetVaultService(vs)
		apiHandler.SetVaultService(vs)
	}
	if err := a.verifyNoOrphanedPluginData(); err != nil {
		return nil, err
	}
	if mode.flushEventsFirst {
		b.flushDeferredEvents()
	}
	valCtx, valCancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	err = plugin.ValidateAll(valCtx, a.plugins, mcp.NewStdioPluginHost(nil, b.pctx.Host))
	valCancel()
	if err != nil {
		return nil, err
	}
	if !mode.flushEventsFirst {
		b.flushDeferredEvents()
	}
	return b, nil
}

func (a *App) RunMCP(ctx context.Context) error {
	b, err := a.bootstrap(ctx, bootstrapMode{
		label:        "MCP",
		httpMode:     false,
		handleRoot:   func(http.Handler) {},
		handleStatic: func(string, fs.FS) {},
	})
	if err != nil {
		return err
	}

	return mcp.RunStdio(ctx, a.gdb, a.plugins, b.pctx.Host, a.mcpTierGate)
}

func (a *App) Run(ctx context.Context) error {
	defer a.geo.Close()

	var rootHandler http.Handler
	var staticMounts []server.StaticMount
	var healthCollector *monitor.Collector
	b, err := a.bootstrap(ctx, bootstrapMode{
		label:    "Run",
		httpMode: true,
		handleRoot: func(h http.Handler) {
			rootHandler = h
		},
		handleStatic: func(prefix string, fsys fs.FS) {
			staticMounts = append(staticMounts, server.StaticMount{Prefix: prefix, FS: fsys})
		},
		afterEndpointSource: func(b *bootstrap) {
			b.apiHandler.SetHost(b.pctx.Host)
			a.Setup(b.pctx, b.apiHandler)
			healthCollector = monitor.NewCollector(30*time.Second,
				monitor.NewRuntimeProvider(),
				monitor.NewDBProvider(a.gdb),
				monitor.NewDiskProvider(""),
			)
			healthCollector.SetProviderSource(func() []plugin.HealthProvider {
				return b.services.HealthProviders()
			})
			a.healthCollector.Store(healthCollector)
			monitor.RegisterRoutes(b.apiHandler.Huma(), healthCollector)
		},
		afterMount: func(b *bootstrap) {
			mountEndpointHTTP(b.apiHandler, b.endpointEngine)
		},
		flushEventsFirst: true,
	})
	if err != nil {
		return err
	}

	pluginCtx, stopPluginContext := context.WithCancel(ctx)
	defer stopPluginContext()

	for _, p := range a.plugins {
		if s, ok := p.(plugin.Starter); ok {
			go s.Start(pluginCtx)
		}
	}
	eventbus.StartReactors(pluginCtx, 0)
	if err := cron.RegisterBackupJob(b.cronEngine, a.cfg); err != nil {
		slog.Error("cron backup registration failed", "err", err)
	}
	go func() {
		if err := b.cronEngine.Start(ctx); err != nil {
			slog.Error("cron start failed", "err", err)
		}
	}()

	domainsRegistered := b.pctx.Host.Hosts().Any() || origin.HasSharedHosts(a.gdb)
	mailReady := false
	if fn, ok := plugin.LookupServiceAs[plugin.MessagingReady](b.services.Lookup, plugin.ServiceMessagingReady); ok {
		mailReady = fn()
	}
	for _, line := range readinessReport(a.cfg, mailReady, domainsRegistered, b.apiHandler.RequireEmailVerification()) {
		slog.Info("readiness", "status", string(line.Status), "check", line.Subject, "detail", line.Detail)
	}
	if err := enforceSecretKeyFloor(a.cfg, domainsRegistered); err != nil {
		return err
	}

	webFS := a.webFS
	if webFS == nil {
		embedded, err := webembed.FS()
		if err != nil {
			if a.cfg.DevWebProxy == "" {
				return err
			}
		} else {
			webFS = embedded
		}
	}
	if a.cfg.DevWebProxy != "" {
		slog.Info("dev web proxy enabled", "target", a.cfg.DevWebProxy)
	}
	apiPrefixes, err := collectAPIPrefixes(a.plugins)
	if err != nil {
		return err
	}
	return a.serve(ctx, serverRunParams{
		mux:               b.mux,
		rootHandler:       rootHandler,
		webFS:             webFS,
		staticMounts:      staticMounts,
		apiHandler:        b.apiHandler,
		services:          b.services,
		cronEngine:        b.cronEngine,
		healthCollector:   healthCollector,
		stopPluginContext: stopPluginContext,
		apiPrefixes:       apiPrefixes,
	})
}
