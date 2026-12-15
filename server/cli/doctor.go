package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

type DoctorCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

type DoctorReport struct {
	OK     bool          `json:"ok"`
	Checks []DoctorCheck `json:"checks"`
}

func newDoctorCommand() *cobra.Command {
	var asJSON bool
	var envPath string
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check local configuration, database path, and runtime prerequisites",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			report := runDoctorChecks(envPath, os.Getenv)
			if err := writeDoctorReport(cmd.OutOrStdout(), report, asJSON); err != nil {
				return err
			}
			if !report.OK {
				return codeErr(1)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "output check results as JSON")
	cmd.Flags().StringVar(&envPath, "env-path", ".env", "dotenv file path to inspect")
	return cmd
}

func runDoctorChecks(envPath string, getenv func(string) string) DoctorReport {
	var checks []DoctorCheck
	ok := true

	secret := strings.TrimSpace(getenv("OCTARQ_SECRET_KEY"))
	if secret == "" {
		ok = false
		checks = append(checks, DoctorCheck{
			Name:   "secret_key",
			Status: "fail",
			Detail: "OCTARQ_SECRET_KEY is not set",
		})
	} else {
		checks = append(checks, DoctorCheck{
			Name:   "secret_key",
			Status: "ok",
			Detail: "OCTARQ_SECRET_KEY is configured",
		})
	}

	listen := strings.TrimSpace(getenv("OCTARQ_LISTEN"))
	if listen == "" {
		listen = ":8080"
	}
	if _, _, err := net.SplitHostPort(listen); err != nil {
		ok = false
		checks = append(checks, DoctorCheck{
			Name:   "listen",
			Status: "fail",
			Detail: fmt.Sprintf("invalid OCTARQ_LISTEN %q: %v", listen, err),
		})
	} else {
		checks = append(checks, DoctorCheck{
			Name:   "listen",
			Status: "ok",
			Detail: fmt.Sprintf("listen address %s is valid", listen),
		})
	}

	driver := strings.ToLower(strings.TrimSpace(getenv("OCTARQ_DB_DRIVER")))
	if driver == "" {
		driver = "sqlite"
	}
	dsn := strings.TrimSpace(getenv("OCTARQ_DB_DSN"))
	if dsn == "" {
		dsn = "octarq.db"
	}
	if driver == "sqlite" || driver == "sqlite3" {
		if dsn == ":memory:" || strings.HasPrefix(dsn, "file::memory:") {
			checks = append(checks, DoctorCheck{
				Name:   "database",
				Status: "ok",
				Detail: "sqlite in-memory mode",
			})
		} else {
			dir := filepath.Dir(dsn)
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				ok = false
				checks = append(checks, DoctorCheck{
					Name:   "database",
					Status: "fail",
					Detail: fmt.Sprintf("sqlite directory %q does not exist", dir),
				})
			} else {
				checks = append(checks, DoctorCheck{
					Name:   "database",
					Status: "ok",
					Detail: fmt.Sprintf("sqlite path %s (directory ready)", dsn),
				})
			}
		}
	} else {
		checks = append(checks, DoctorCheck{
			Name:   "database",
			Status: "ok",
			Detail: fmt.Sprintf("external driver %s configured", driver),
		})
	}

	if envPath != "" {
		if _, err := os.Stat(envPath); err != nil {
			checks = append(checks, DoctorCheck{
				Name:   "env_file",
				Status: "warn",
				Detail: fmt.Sprintf("%s not found (relying on process environment)", envPath),
			})
		} else {
			checks = append(checks, DoctorCheck{
				Name:   "env_file",
				Status: "ok",
				Detail: fmt.Sprintf("%s present", envPath),
			})
		}
	}

	geoPath := strings.TrimSpace(getenv("OCTARQ_GEOIP_DB"))
	if geoPath == "" {
		geoPath = "GeoLite2-City.mmdb"
	}
	if _, err := os.Stat(geoPath); err != nil {
		checks = append(checks, DoctorCheck{
			Name:   "geoip",
			Status: "warn",
			Detail: fmt.Sprintf("%s not found (geo analytics disabled)", geoPath),
		})
	} else {
		checks = append(checks, DoctorCheck{
			Name:   "geoip",
			Status: "ok",
			Detail: fmt.Sprintf("%s present", geoPath),
		})
	}

	redisURL := strings.TrimSpace(getenv("OCTARQ_REDIS_URL"))
	if redisURL == "" {
		checks = append(checks, DoctorCheck{
			Name:   "redis",
			Status: "ok",
			Detail: "not configured (running in SQLite-only mode)",
		})
	} else {
		checks = append(checks, DoctorCheck{
			Name:   "redis",
			Status: "ok",
			Detail: "OCTARQ_REDIS_URL configured",
		})
	}

	return DoctorReport{OK: ok, Checks: checks}
}

func writeDoctorReport(w io.Writer, report DoctorReport, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	for _, c := range report.Checks {
		if _, err := fmt.Fprintf(w, "[%-4s] %-12s %s\n", strings.ToUpper(c.Status), c.Name, c.Detail); err != nil {
			return err
		}
	}
	return nil
}
