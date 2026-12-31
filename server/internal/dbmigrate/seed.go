package dbmigrate

import (
	"context"
	"fmt"
	"io"
	"strings"

	dbpkg "github.com/octarq-org/octarq/server/internal/db"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

func runSeedCommand(args []string, plugins []plugin.Plugin, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		printSeedUsage(stdout)
		return 0
	}
	if len(args) > 0 {
		fmt.Fprintf(stderr, "db seed: unexpected arguments: %s\n", strings.Join(args, " "))
		return 2
	}
	if err := RunSeed(plugins, stdout); err != nil {
		fmt.Fprintf(stderr, "db seed: %v\n", err)
		return 1
	}
	return 0
}

func printSeedUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: db seed")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Runs every plugin that implements plugin.Seeder after confirming the schema is current.")
	fmt.Fprintln(w, "Seeders must be idempotent; the run is rolled back when any seeder fails.")
}

func RunSeed(plugins []plugin.Plugin, stdout io.Writer) error {
	if stdout == nil {
		stdout = io.Discard
	}
	_, gdb, err := openDatabase()
	if err != nil {
		return err
	}
	defer closeDatabase(gdb)
	upgrade, err := dbpkg.CheckSchemaVersion(gdb)
	if err != nil {
		return err
	}
	plan, err := dbpkg.PluginMigrationPlan(gdb, plugins)
	if err != nil {
		return err
	}
	pending := 0
	for _, entry := range plan {
		if !entry.Applied {
			pending++
		}
	}
	if upgrade || pending > 0 {
		return fmt.Errorf("database schema is not current; run db migrate up first")
	}
	seeders := make([]plugin.Seeder, 0, len(plugins))
	for _, p := range plugins {
		if s, ok := p.(plugin.Seeder); ok {
			seeders = append(seeders, s)
		}
	}
	if len(seeders) == 0 {
		fmt.Fprintln(stdout, "no seeders registered")
		return nil
	}
	err = gdb.Transaction(func(tx *gorm.DB) error {
		for _, s := range seeders {
			if err := s.Seed(context.Background(), tx); err != nil {
				return fmt.Errorf("seeder %q: %w", s.Name(), err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, s := range seeders {
		fmt.Fprintf(stdout, "seeded %s\n", s.Name())
	}
	return nil
}
