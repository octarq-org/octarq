package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/octarq-org/octarq/server/boot"
	"github.com/octarq-org/octarq/server/cli"
	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/internal/dbmigrate"
	"github.com/octarq-org/octarq/server/internal/ipc"
	"github.com/octarq-org/octarq/server/internal/monitor"
	"github.com/octarq-org/octarq/server/plugin"
)

func main() {
	if err := boot.ConfigureLogger(os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return cli.Execute(ctx, args, stdout, stderr, cli.Deps{
		Name: "octarq",
		PrintVersion: func(w io.Writer) {
			info := config.Get()
			fmt.Fprintf(w, "octarq %s (commit %s, built %s)\n", info.Version, info.Commit, info.BuiltAt)
		},
		Boot:    bootServer,
		MCP:     runMCPServer,
		OpenAPI: runOpenAPI,
		Codegen: runCodegenCommand,
		Dev:     runDevCommand,
		DB:      runDBCommand,
		Backup:  runBackupCommand,
		Restore: runRestoreCommand,
		Plugin:  runPluginCommand,
		New:     runNewCommand,
		ApplyServerFlags: func(port, host, configPath string) error {
			return applyServerFlags(port, host, configPath)
		},
		ServiceName:    "octarq",
		ServiceDisplay: "Octarq Ops Platform",
		ServiceDesc:    "Octarq single-binary ops platform (links, email, domains).",
	})
}

func applyServerFlags(port, host, configPath string) error {
	return boot.ApplyServerFlags(port, host, configPath)
}

func splitListen(listen string) (host, port string) {
	return boot.SplitListen(listen)
}

func composePluginsForCLI() []plugin.Plugin {
	return boot.ComposePlugins(customPlugins())
}

func runMCPServer(ctx context.Context) int {
	return boot.RunMCP(ctx, composePluginsForCLI())
}

func runMCPServerWith(ctx context.Context, plugins []plugin.Plugin) int {
	return boot.RunMCP(ctx, plugins)
}

func runOpenAPI(stdout io.Writer) int {
	return boot.RunOpenAPI(stdout, composePluginsForCLI())
}

func runCodegenCommand(args []string) int {
	return cli.RunCodegen(args, os.Stdout, os.Stderr)
}

func runDevCommand(args []string) int {
	return cli.RunDev(args, os.Stdout, os.Stderr)
}

func runDBCommand(args []string) int {
	return dbmigrate.Run(args, composePluginsForCLI(), os.Stdout, os.Stderr)
}

func bootServer(ctx context.Context) int {
	return boot.BootServer(ctx, composePluginsForCLI())
}

func startIPCDaemon(ctx context.Context, version string, collector func() *monitor.Collector) {
	boot.StartIPCDaemon(ctx, version, collector)
}

func newIPCDaemon(version string, collector func() *monitor.Collector) *ipc.Daemon {
	return boot.NewIPCDaemon(version, collector)
}
