package dbmigrate

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/idempotency"
	"github.com/octarq-org/octarq/server/internal/db"
	"github.com/octarq-org/octarq/server/internal/eventbus"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

type UpOptions struct {
	DryRun            bool
	AllowIrreversible bool
}

func Run(args []string, plugins []plugin.Plugin, stdout, stderr io.Writer) int {
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}
	switch args[0] {
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	case "migrate":
		return runMigrate(args[1:], plugins, stdout, stderr)
	case "seed":
		return runSeedCommand(args[1:], plugins, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "db: unknown command %q (try: migrate status, migrate up, seed)\n", args[0])
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: db migrate <status|up> [flags] | db seed")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  migrate status   Show the schema version and plugin migration state")
	fmt.Fprintln(w, "  migrate up       Back up when needed and apply pending core and plugin migrations")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags for migrate up:")
	fmt.Fprintln(w, "  --dry-run              Show the pending plan without writing to the database or backups")
	fmt.Fprintln(w, "  --allow-irreversible   Permit migrations marked irreversible")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Seed:")
	fmt.Fprintln(w, "  seed             Run plugin.Seeder implementations against a current schema")
}

func printUpUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: db migrate up [--dry-run] [--allow-irreversible]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  --dry-run              Show the pending plan without writing to the database or backups")
	fmt.Fprintln(w, "  --allow-irreversible   Permit migrations marked irreversible")
}

func runMigrate(args []string, plugins []plugin.Plugin, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "db migrate: missing subcommand (try: status, up)")
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	case "status":
		if len(args) == 2 && (args[1] == "help" || args[1] == "-h" || args[1] == "--help") {
			printUsage(stdout)
			return 0
		}
		if len(args) > 1 {
			fmt.Fprintf(stderr, "db migrate status: unexpected arguments: %s\n", strings.Join(args[1:], " "))
			return 2
		}
		return runStatus(plugins, stdout, stderr)
	case "up":
		return runUpCommand(args[1:], plugins, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "db migrate: unknown command %q (try: status, up)\n", args[0])
		return 2
	}
}

func runUpCommand(args []string, plugins []plugin.Plugin, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		printUpUsage(stdout)
		return 0
	}
	fs := flag.NewFlagSet("db migrate up", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var opts UpOptions
	fs.BoolVar(&opts.DryRun, "dry-run", false, "show the pending plan without writing")
	fs.BoolVar(&opts.AllowIrreversible, "allow-irreversible", false, "permit irreversible migrations")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "db migrate up: unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if err := RunUp(opts, plugins, stdout); err != nil {
		fmt.Fprintf(stderr, "db migrate up: %v\n", err)
		return 1
	}
	return 0
}

func runStatus(plugins []plugin.Plugin, stdout, stderr io.Writer) int {
	_, gdb, err := openDatabase()
	if err != nil {
		fmt.Fprintf(stderr, "db migrate status: %v\n", err)
		return 1
	}
	defer closeDatabase(gdb)
	if err := WriteStatus(gdb, plugins, stdout); err != nil {
		fmt.Fprintf(stderr, "db migrate status: %v\n", err)
		return 1
	}
	return 0
}

func openDatabase() (*config.Config, *gorm.DB, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, fmt.Errorf("load configuration: %w", err)
	}
	gdb, err := db.Open(cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("open the database: %w", err)
	}
	return cfg, gdb, nil
}

func closeDatabase(gdb *gorm.DB) {
	if gdb == nil {
		return
	}
	sqlDB, err := gdb.DB()
	if err == nil {
		_ = sqlDB.Close()
	}
}

func WriteStatus(gdb *gorm.DB, plugins []plugin.Plugin, w io.Writer) error {
	upgrade, err := db.CheckSchemaVersion(gdb)
	if err != nil {
		return err
	}
	recorded, err := db.SchemaVersionOf(gdb)
	if err != nil {
		return err
	}
	plan, err := db.PluginMigrationPlan(gdb, plugins)
	if err != nil {
		return err
	}
	if upgrade {
		fmt.Fprintf(w, "schema version: %d -> %d (upgrade pending)\n", recorded, db.SchemaVersion)
	} else {
		fmt.Fprintf(w, "schema version: %d (current)\n", recorded)
	}
	if len(plan) == 0 {
		fmt.Fprintln(w, "plugin migrations: none")
		return nil
	}
	fmt.Fprintln(w, "plugin migrations:")
	for _, entry := range plan {
		if entry.Applied {
			fmt.Fprintf(w, "  applied  %s at %s\n", entry.ID, entry.AppliedAt.UTC().Format(time.RFC3339))
			continue
		}
		line := "  pending  " + entry.ID
		if entry.Irreversible {
			line += " [irreversible]"
		}
		fmt.Fprintln(w, line)
	}
	return nil
}

func RunUp(opts UpOptions, plugins []plugin.Plugin, stdout io.Writer) error {
	if stdout == nil {
		stdout = io.Discard
	}
	cfg, gdb, err := openDatabase()
	if err != nil {
		return err
	}
	defer closeDatabase(gdb)
	upgrade, err := db.CheckSchemaVersion(gdb)
	if err != nil {
		return err
	}
	recorded, err := db.SchemaVersionOf(gdb)
	if err != nil {
		return err
	}
	declared, err := db.PluginMigrationPlan(gdb, plugins)
	if err != nil {
		return err
	}
	var pending []db.PluginMigrationStatus
	for _, entry := range declared {
		if !entry.Applied {
			pending = append(pending, entry)
		}
	}
	if !upgrade && len(pending) == 0 {
		fmt.Fprintln(stdout, "no pending migrations")
		return nil
	}
	if opts.DryRun {
		fmt.Fprintln(stdout, "dry run: no changes applied")
		if upgrade {
			fmt.Fprintf(stdout, "would apply schema upgrade: %d -> %d\n", recorded, db.SchemaVersion)
		}
		for _, entry := range pending {
			line := "would apply " + entry.ID
			if entry.Irreversible {
				line += " [irreversible]"
			}
			fmt.Fprintln(stdout, line)
		}
		return nil
	}
	var blocked []string
	for _, entry := range pending {
		if entry.Irreversible && !opts.AllowIrreversible {
			blocked = append(blocked, entry.ID)
		}
	}
	if len(blocked) > 0 {
		return fmt.Errorf("refusing to apply irreversible plugin migrations without --allow-irreversible: %s", strings.Join(blocked, ", "))
	}
	var backupPath string
	if (upgrade || len(pending) > 0) && gdb.Migrator().HasTable(&models.User{}) {
		backupPath, err = BackupBeforeMigration(cfg)
		if err != nil {
			return err
		}
	}
	fail := func(err error) error {
		if backupPath == "" {
			return err
		}
		return fmt.Errorf("%w; restore the pre-migration backup at %s", err, backupPath)
	}
	extra := append(eventbus.Models(), idempotency.Models()...)
	for _, p := range plugins {
		extra = append(extra, p.Models()...)
	}
	if err := db.Migrate(gdb, extra...); err != nil {
		return fail(err)
	}
	if _, err := db.ApplyCoreMigrations(gdb); err != nil {
		return fail(err)
	}
	applied, err := db.ApplyPluginMigrationsWithOptions(gdb, plugins, db.ApplyPluginMigrationOptions{AllowIrreversible: opts.AllowIrreversible})
	if err != nil {
		return fail(err)
	}
	if err := db.RecordSchemaVersion(gdb, db.SchemaVersion); err != nil {
		return fail(err)
	}
	if upgrade {
		fmt.Fprintf(stdout, "schema version: %d -> %d\n", recorded, db.SchemaVersion)
	} else {
		fmt.Fprintf(stdout, "schema version: %d (current)\n", recorded)
	}
	for _, id := range applied {
		fmt.Fprintf(stdout, "applied plugin migration: %s\n", id)
	}
	if backupPath != "" {
		fmt.Fprintf(stdout, "backup: %s\n", backupPath)
		slog.Info("pre-migration backup written", "path", backupPath, "driver", cfg.DBDriver)
	}
	return nil
}

func BackupBeforeMigration(cfg *config.Config) (string, error) {
	dir := filepath.Join(filepath.Dir(cfg.StorageDir), "backups")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("create the backup directory %q: %w", dir, err)
	}
	name := "octarq-premigrate-" + time.Now().UTC().Format("20060102-150405") + ".db"
	if cfg.DBDriver == "postgres" || cfg.DBDriver == "mysql" {
		name = name[:len(name)-3] + ".sql"
	}
	path := filepath.Join(dir, name)
	if err := db.Backup(cfg, path); err != nil {
		return "", fmt.Errorf("back up the database before the schema upgrade: %w", err)
	}
	return path, nil
}
