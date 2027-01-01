package boot

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/octarq-org/octarq/server/app"
	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/internal/dbmigrate"
	"github.com/octarq-org/octarq/server/internal/ipc"
	"github.com/octarq-org/octarq/server/internal/mcp"
	"github.com/octarq-org/octarq/server/internal/monitor"
	"github.com/octarq-org/octarq/server/openapi"
	"github.com/octarq-org/octarq/server/pkg/telemetry"
	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/plugins/builtin"
)

type Options struct {
	Name         string
	Plugins      []plugin.Plugin
	Version      func(io.Writer)
	HTTPTierGate plugin.HTTPTierGate
	MCPTierGate  plugin.TierGate
}

var bootServerWithGates = bootServer
var runMCPWithGates = runMCP

func Run(ctx context.Context, args []string, stdout, stderr io.Writer, opts Options) int {
	name := opts.Name
	if name == "" {
		name = "octarq"
	}
	printVersion := opts.Version
	if printVersion == nil {
		printVersion = func(w io.Writer) {
			info := config.Get()
			fmt.Fprintf(w, "%s %s (commit %s, built %s)\n", name, info.Version, info.Commit, info.BuiltAt)
		}
	}

	if len(args) > 0 {
		switch args[0] {
		case "version", "--version", "-version":
			printVersion(stdout)
			return 0
		case "help", "-h", "--help":
			printUsage(stdout, name)
			return 0
		case "openapi":
			if len(args) > 1 {
				fmt.Fprintf(stderr, "%s openapi: unexpected arguments: %s\n", name, strings.Join(args[1:], " "))
				return 2
			}
			return RunOpenAPI(stdout, ComposePlugins(opts.Plugins))
		case "mcp":
			if err := ConfigureLogger(stderr); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			return runMCPWithGates(ctx, ComposePlugins(opts.Plugins), opts.MCPTierGate)
		case "db":
			return dbmigrate.Run(args[1:], ComposePlugins(opts.Plugins), stdout, stderr)
		case "server":
			fs := flag.NewFlagSet(name+" server", flag.ContinueOnError)
			fs.SetOutput(stderr)
			var port, host, configPath string
			fs.StringVar(&port, "port", "", "TCP port to listen on (overrides OCTARQ_LISTEN)")
			fs.StringVar(&host, "host", "", "interface to bind (overrides OCTARQ_LISTEN)")
			fs.StringVar(&configPath, "config", "", "dotenv file to load before boot (Fail-Closed on error)")
			if err := fs.Parse(args[1:]); err != nil {
				return 2
			}
			if fs.NArg() != 0 {
				fmt.Fprintf(stderr, "%s server: unexpected arguments: %s\n", name, strings.Join(fs.Args(), " "))
				return 2
			}
			if err := ApplyServerFlags(port, host, configPath); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			if err := ConfigureLogger(stderr); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			return bootServerWithGates(ctx, ComposePlugins(opts.Plugins), opts.HTTPTierGate, opts.MCPTierGate)
		default:
			fmt.Fprintf(stderr, "%s: unknown command %q (try: server, mcp, db, openapi, version, help)\n", name, args[0])
			return 2
		}
	}

	if err := ConfigureLogger(stderr); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return bootServerWithGates(ctx, ComposePlugins(opts.Plugins), opts.HTTPTierGate, opts.MCPTierGate)
}

func printUsage(w io.Writer, name string) {
	fmt.Fprintf(w, "usage: %s [command]\n\n", name)
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  server    Start the HTTP service (default)")
	fmt.Fprintln(w, "  mcp       Run the Model Context Protocol server over stdio")
	fmt.Fprintln(w, "  db        Inspect or apply database migrations or seed data (db migrate status|up, db seed)")
	fmt.Fprintln(w, "  openapi   Print the published OpenAPI specification")
	fmt.Fprintln(w, "  version   Print build metadata")
	fmt.Fprintln(w, "  help      Show this help message")
}

func ConfigureLogger(stderr io.Writer) error {
	level, err := config.LogLevel()
	if err != nil {
		return err
	}
	baseHandler := slog.NewJSONHandler(stderr, &slog.HandlerOptions{Level: level})
	slog.SetDefault(slog.New(&telemetry.TraceLogHandler{Handler: baseHandler}))
	return nil
}

func ComposePlugins(extra []plugin.Plugin) []plugin.Plugin {
	plugins := builtin.Default()
	return append(plugins, extra...)
}

func ApplyServerFlags(port, host, configPath string) error {
	if configPath != "" {
		if err := config.LoadDotEnv(configPath); err != nil {
			return fmt.Errorf("load --config %q: %w", configPath, err)
		}
	}
	if port == "" && host == "" {
		return nil
	}
	listen := os.Getenv("OCTARQ_LISTEN")
	if listen == "" {
		listen = ":8080"
	}
	baseHost, basePort := SplitListen(listen)
	if host != "" {
		baseHost = host
	}
	if port != "" {
		basePort = strings.TrimPrefix(port, ":")
	}
	if baseHost == "" {
		baseHost = ":"
	}
	if strings.HasSuffix(baseHost, ":") {
		_ = os.Setenv("OCTARQ_LISTEN", baseHost+basePort)
	} else {
		_ = os.Setenv("OCTARQ_LISTEN", baseHost+":"+basePort)
	}
	return nil
}

func SplitListen(listen string) (host, port string) {
	if i := strings.LastIndex(listen, ":"); i >= 0 {
		return listen[:i], listen[i+1:]
	}
	return listen, ""
}

func RunMCP(ctx context.Context, plugins []plugin.Plugin) int {
	return runMCP(ctx, plugins, nil)
}

func runMCP(ctx context.Context, plugins []plugin.Plugin, gate plugin.TierGate) int {
	if _, err := config.Load(); err != nil {
		slog.Error("mcp failed", "err", err)
		return 1
	}
	if err := plugin.ValidateAll(ctx, plugins, plugin.EnsureHost(nil)); err != nil {
		slog.Error("mcp failed", "err", err)
		return 1
	}
	if err := mcp.RunWithPlugins(ctx, plugins, gate); err != nil {
		slog.Error("mcp failed", "err", err)
		return 1
	}
	return 0
}

func RunOpenAPI(stdout io.Writer, plugins []plugin.Plugin) int {
	if err := openapi.Generate(stdout, plugins); err != nil {
		slog.Error("openapi generation failed", "err", err)
		return 1
	}
	return 0
}

func BootServer(ctx context.Context, plugins []plugin.Plugin) int {
	return bootServer(ctx, plugins, nil, nil)
}

type bootApplier interface {
	WithHTTPTierGate(plugin.HTTPTierGate) *app.App
	WithMCPTierGate(plugin.TierGate) *app.App
	Use(plugin.Plugin)
}

func applyBootOptions(a bootApplier, plugins []plugin.Plugin, httpGate plugin.HTTPTierGate, mcpGate plugin.TierGate) {
	a.WithHTTPTierGate(httpGate)
	a.WithMCPTierGate(mcpGate)
	for _, p := range plugins {
		a.Use(p)
	}
}

func bootServer(ctx context.Context, plugins []plugin.Plugin, httpGate plugin.HTTPTierGate, mcpGate plugin.TierGate) int {
	a, err := app.New()
	if err != nil {
		slog.Error("init failed", "err", err)
		return 1
	}
	applyBootOptions(a, plugins, httpGate, mcpGate)
	StartIPCDaemon(ctx, config.Get().Version, a.HealthCollector)
	if err := a.Run(ctx); err != nil {
		slog.Error("run failed", "err", err)
		return 1
	}
	return 0
}

func StartIPCDaemon(ctx context.Context, version string, collector func() *monitor.Collector) {
	socketPath := ipc.SocketPath()
	lis, err := ipc.Listen(socketPath)
	if err != nil {
		slog.Error("ipc listen failed; status/top/reload unavailable", "socket", socketPath, "err", err)
		return
	}
	daemon := NewIPCDaemon(version, collector)
	go func() {
		if err := daemon.Serve(ctx, lis); err != nil {
			slog.Error("ipc serve failed", "err", err)
		}
	}()
}

func NewIPCDaemon(version string, collector func() *monitor.Collector) *ipc.Daemon {
	started := time.Now()
	return &ipc.Daemon{
		Version: version,
		Started: started,
		OnReload: func(ctx context.Context) ([]string, error) {
			if _, err := config.Load(); err != nil {
				return nil, err
			}
			level, err := config.LogLevel()
			if err != nil {
				return nil, err
			}
			baseHandler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: level})
			slog.SetDefault(slog.New(baseHandler))
			return []string{"log.level"}, nil
		},
		OnMetrics: func(ctx context.Context) (*ipc.MetricsReply, error) {
			c := collector()
			if c == nil {
				return &ipc.MetricsReply{Overall: "unknown"}, nil
			}
			report := c.LatestReport(ctx)
			rep := &ipc.MetricsReply{
				Overall:   string(report.Overall),
				CheckedAt: report.CheckedAt,
			}
			for _, p := range report.Providers {
				rep.Providers = append(rep.Providers, ipc.ProviderMetric{
					Name:   p.Name,
					Status: string(p.Status),
					Detail: p.Message,
				})
			}
			return rep, nil
		},
	}
}
