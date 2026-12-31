package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/octarq-org/octarq/server/clitop"
	"github.com/octarq-org/octarq/server/internal/ipc"
	"github.com/spf13/cobra"
)

func newServerCmd(d Deps) *cobra.Command {
	var port, host, configPath string
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Start the HTTP/Web service (default command)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if d.Boot == nil {
				return fmt.Errorf("server is not supported by %s", cmd.Root().Name())
			}
			if d.ApplyServerFlags != nil {
				if err := d.ApplyServerFlags(port, host, configPath); err != nil {
					return err
				}
			}
			return codeErr(d.Boot(cmd.Context()))
		},
	}
	cmd.Flags().StringVar(&port, "port", "", "TCP port to listen on (overrides OCTARQ_LISTEN)")
	cmd.Flags().StringVar(&host, "host", "", "interface to bind (overrides OCTARQ_LISTEN)")
	cmd.Flags().StringVar(&configPath, "config", "", "dotenv file to load before boot (Fail-Closed on error)")
	return cmd
}

func newMCPCommand(d Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Run the Model Context Protocol server over stdio",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if d.MCP == nil {
				return fmt.Errorf("mcp is not supported by %s", cmd.Root().Name())
			}
			return codeErr(d.MCP(cmd.Context()))
		},
	}
}

func newOpenAPICommand(d Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "openapi",
		Short: "Print the published OpenAPI specification",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if d.OpenAPI == nil {
				return fmt.Errorf("openapi is not supported by %s", cmd.Root().Name())
			}
			return codeErr(d.OpenAPI(cmd.OutOrStdout()))
		},
	}
}

func newCodegenCommand(d Deps) *cobra.Command {
	var specFlag string
	var outFlag string
	var configFlag string
	cmd := &cobra.Command{
		Use:   "codegen",
		Short: "Generate TypeScript client, Zod schemas, and TanStack Query hooks",
		Long: `Generate deterministic TypeScript API files (types.ts, schemas.ts, client.ts, hooks.ts, index.ts) from an OpenAPI JSON document.

Flags:
  --spec <file>    Path to OpenAPI JSON file, or - to read from stdin.
  --out <dir>      Output directory (default: web/src/api/generated).
  --config <file>  Path to octarq.yaml (default: octarq.yaml when present).

When --spec is omitted, octarq.yaml is loaded and its codegen section is used:
  codegen:
    openapi: go run ./cmd/server openapi
    spec: openapi.json
    out: web/src/api/generated
Specify either codegen.openapi or codegen.spec (not both). Relative paths resolve against the config file directory.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("unexpected arguments: %v", args)
			}
			var forwarded []string
			if cmd.Flags().Changed("spec") {
				forwarded = append(forwarded, "--spec", specFlag)
			}
			if cmd.Flags().Changed("out") {
				forwarded = append(forwarded, "--out", outFlag)
			}
			if cmd.Flags().Changed("config") {
				forwarded = append(forwarded, "--config", configFlag)
			}
			if d.Codegen != nil {
				return codeErr(d.Codegen(forwarded))
			}
			return codeErr(RunCodegen(forwarded, cmd.OutOrStdout(), cmd.ErrOrStderr()))
		},
	}
	cmd.Flags().StringVar(&specFlag, "spec", "", "OpenAPI JSON file path, or - for stdin")
	cmd.Flags().StringVar(&outFlag, "out", "", "Output directory (default: web/src/api/generated)")
	cmd.Flags().StringVar(&configFlag, "config", "", "Config file path (default: octarq.yaml when present)")
	return cmd
}

func newDevCommand(d Deps) *cobra.Command {
	var dirFlag string
	var portFlag string
	var webPortFlag string
	cmd := &cobra.Command{
		Use:   "dev",
		Short: "Run the backend, Vite dev server, and typed API regeneration",
		Long: `Run a standalone octarq app in development.

Starts Air for the Go backend, Vite for the application UI with hot module reload, and a watcher that regenerates TypeScript API types when Go code or octarq.yaml changes.

Requirements:
  octarq.yaml in the app directory
  air on PATH or in $(go env GOPATH)/bin
  pnpm on PATH
  Backend port and web port must differ

Flags:
  --dir <app>         App directory (default: .)
  --port <port>       Backend port (default: OCTARQ_PORT or 8680)
  --web-port <port>   Vite dev server port (default: 5173)`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var forwarded []string
			if cmd.Flags().Changed("dir") {
				forwarded = append(forwarded, "--dir", dirFlag)
			}
			if cmd.Flags().Changed("port") {
				forwarded = append(forwarded, "--port", portFlag)
			}
			if cmd.Flags().Changed("web-port") {
				forwarded = append(forwarded, "--web-port", webPortFlag)
			}
			if d.Dev != nil {
				return codeErr(d.Dev(forwarded))
			}
			return codeErr(RunDev(forwarded, cmd.OutOrStdout(), cmd.ErrOrStderr()))
		},
	}
	cmd.Flags().StringVar(&dirFlag, "dir", "", "App directory (default: .)")
	cmd.Flags().StringVar(&portFlag, "port", "", "Backend port (default: OCTARQ_PORT or 8680)")
	cmd.Flags().StringVar(&webPortFlag, "web-port", "", "Vite dev server port (default: 5173)")
	return cmd
}

func newDBCommand(d Deps) *cobra.Command {
	return &cobra.Command{
		Use:                "db",
		Short:              "Inspect or apply database migrations and seed data",
		Long:               "Inspect or apply database migrations.\n\nCommands:\n  migrate status   Show the schema version and plugin migration state\n  migrate up       Apply pending core and plugin migrations\n  seed             Run plugin.Seeder implementations against a current schema\n\nFlags for migrate up:\n  --dry-run              Show the pending plan without writing\n  --allow-irreversible   Permit migrations marked irreversible",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if d.DB == nil {
				return fmt.Errorf("db is not supported by %s", cmd.Root().Name())
			}
			return codeErr(d.DB(args))
		},
	}
}

func newBackupCommand(d Deps) *cobra.Command {
	var out string
	var remote bool
	var encrypt bool
	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Back up the database",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if d.Backup == nil {
				return fmt.Errorf("backup is not supported by %s", cmd.Root().Name())
			}
			args := []string{}
			if out != "" {
				args = append(args, "--out", out)
			}
			if remote {
				args = append(args, "--remote")
			}
			if cmd.Flags().Changed("encrypt") {
				if encrypt {
					args = append(args, "--encrypt=true")
				} else {
					args = append(args, "--encrypt=false")
				}
			}
			return codeErr(d.Backup(args))
		},
	}
	cmd.Flags().StringVarP(&out, "out", "o", "", "output file path for backup")
	cmd.Flags().BoolVar(&remote, "remote", false, "upload encrypted backup to configured remote S3/R2 storage")
	cmd.Flags().BoolVar(&encrypt, "encrypt", true, "encrypt backup with AES-256-GCM before saving/uploading")
	return cmd
}

func newRestoreCommand(d Deps) *cobra.Command {
	var in string
	var fromS3 string
	var decrypt bool
	var yes bool
	cmd := &cobra.Command{
		Use:   "restore",
		Short: "Restore the database from a backup file",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if d.Restore == nil {
				return fmt.Errorf("restore is not supported by %s", cmd.Root().Name())
			}
			var args []string
			if in != "" {
				args = append(args, "--in", in)
			}
			if fromS3 != "" {
				args = append(args, "--from-s3", fromS3)
			}
			if decrypt {
				args = append(args, "--decrypt")
			}
			if yes {
				args = append(args, "--yes")
			}
			return codeErr(d.Restore(args))
		},
	}
	cmd.Flags().StringVarP(&in, "in", "i", "", "input backup file path (required unless --from-s3 is used)")
	cmd.Flags().StringVar(&fromS3, "from-s3", "", "restore directly from remote S3 snapshot key (or 'latest')")
	cmd.Flags().BoolVar(&decrypt, "decrypt", false, "decrypt backup file using OCTARQ_SECRET_KEY before restoring")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "confirm restore without prompt")
	_ = cmd.Flags().Bool("confirm", false, "alias of --yes")
	return cmd
}

func newPluginCommand(d Deps) *cobra.Command {
	cmd := &cobra.Command{
		Use:                "plugin",
		Short:              "Plugin utilities (new: scaffold a plugin skeleton)",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if d.Plugin == nil {
				return fmt.Errorf("plugin is not supported by %s", cmd.Root().Name())
			}
			if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
				fmt.Fprintf(cmd.OutOrStdout(), "usage: %s plugin new <name> [flags]\n", cmd.Root().Name())
				return nil
			}
			return codeErr(d.Plugin(args))
		},
	}
	return cmd
}

func newAppCommand(d Deps) *cobra.Command {
	return &cobra.Command{
		Use:                "new",
		Short:              "Scaffold a standalone octarq app repository",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if d.New == nil {
				return fmt.Errorf("new is not supported by %s", cmd.Root().Name())
			}
			if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
				fmt.Fprintf(cmd.OutOrStdout(), "usage: %s new <app> [flags]\n", cmd.Root().Name())
				return nil
			}
			return codeErr(d.New(args))
		},
	}
}

func newStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show daemon vitals via the control socket",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 10*time.Second)
			defer cancel()
			reply, err := ipc.NewClient(ipc.SocketPath()).Status(ctx)
			if err != nil {
				return fmt.Errorf("daemon unreachable: %w", err)
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "version: %s  uptime: %s  pid: %d\n", reply.Version, formatDuration(reply.UptimeSecs), reply.PID)
			fmt.Fprintf(out, "goroutines: %d  mem: %s\n", reply.Goroutines, formatBytes(reply.MemAlloc))
			return nil
		},
	}
}

func newReloadCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "reload",
		Short: "Ask the daemon to re-read safe config keys",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 15*time.Second)
			defer cancel()
			reply, err := ipc.NewClient(ipc.SocketPath()).Reload(ctx)
			if err != nil {
				return fmt.Errorf("daemon unreachable: %w", err)
			}
			if len(reply.Applied) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "reloaded (no keys changed)")
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "reloaded: %s\n", strings.Join(reply.Applied, ", "))
			return nil
		},
	}
}

func newTopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "top",
		Short: "Live terminal dashboard for daemon vitals (plain text when piped)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return codeErr(clitop.RunTop(cmd.Context(), cmd.OutOrStdout(), ipc.SocketPath()))
		},
	}
}

func newSetupCommand() *cobra.Command {
	var envPath string
	var force bool
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Interactive first-boot wizard (writes .env)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return codeErr(clitop.RunSetup(cmd.Context(), cmd.OutOrStdout(), envPath, force))
		},
	}
	cmd.Flags().StringVar(&envPath, "env-path", ".env", "dotenv file to write")
	cmd.Flags().BoolVar(&force, "force", false, "overwrite an existing non-empty file")
	return cmd
}

func newVersionCommand(d Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print build metadata",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if d.PrintVersion != nil {
				d.PrintVersion(cmd.OutOrStdout())
			}
			return nil
		},
	}
}

func newCompletionCommand(name string) *cobra.Command {
	return &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion scripts",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := cmd.Root()
			out := cmd.OutOrStdout()
			switch args[0] {
			case "bash":
				return root.GenBashCompletion(out)
			case "zsh":
				return root.GenZshCompletion(out)
			case "fish":
				return root.GenFishCompletion(out, true)
			case "powershell":
				return root.GenPowerShellCompletion(out)
			default:
				return fmt.Errorf("unsupported shell %q (try: bash, zsh, fish, powershell)", args[0])
			}
		},
	}
}
