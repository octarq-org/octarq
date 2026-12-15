package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/octarq-org/octarq/server/config"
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
			getenv := os.Getenv
			if envPath != "" {
				if dotEnvVals, err := loadDotEnvMap(envPath); err == nil && len(dotEnvVals) > 0 {
					getenv = func(k string) string {
						if v, ok := os.LookupEnv(k); ok {
							return v
						}
						return dotEnvVals[k]
					}
				}
			}
			report := runDoctorChecks(envPath, getenv)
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

func loadDotEnvMap(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	vals := make(map[string]string)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		trimmed := strings.TrimSpace(val)
		switch {
		case strings.HasPrefix(trimmed, `"`) && strings.HasSuffix(trimmed, `"`) && len(trimmed) >= 2:
			val = trimmed[1 : len(trimmed)-1]
		case strings.HasPrefix(trimmed, "'") && strings.HasSuffix(trimmed, "'") && len(trimmed) >= 2:
			val = trimmed[1 : len(trimmed)-1]
		default:
			for i := 0; i < len(val); i++ {
				if val[i] == '#' && (i == 0 || val[i-1] == ' ' || val[i-1] == '\t') {
					val = val[:i]
					break
				}
			}
			val = strings.TrimSpace(val)
		}
		vals[key] = val
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return vals, nil
}

func runDoctorChecks(envPath string, getenv func(string) string) DoctorReport {
	var checks []DoctorCheck
	ok := true

	driver := strings.ToLower(strings.TrimSpace(getenv("OCTARQ_DB_DRIVER")))
	if driver == "" {
		driver = "sqlite"
	}
	rawDSN := strings.TrimSpace(getenv("OCTARQ_DB_DSN"))
	redisURL := strings.TrimSpace(getenv("OCTARQ_REDIS_URL"))
	provisioned := driver == "postgres" || driver == "mysql" || redisURL != ""

	secret := strings.TrimSpace(getenv("OCTARQ_SECRET_KEY"))
	switch {
	case secret == "":
		ok = false
		checks = append(checks, DoctorCheck{
			Name:   "secret_key",
			Status: "fail",
			Detail: "OCTARQ_SECRET_KEY is not set",
		})
	case len(secret) < config.MinSecretKeyLen:
		if provisioned {
			ok = false
			checks = append(checks, DoctorCheck{
				Name:   "secret_key",
				Status: "fail",
				Detail: fmt.Sprintf("OCTARQ_SECRET_KEY must be at least %d bytes for provisioned backends", config.MinSecretKeyLen),
			})
		} else {
			checks = append(checks, DoctorCheck{
				Name:   "secret_key",
				Status: "warn",
				Detail: fmt.Sprintf("OCTARQ_SECRET_KEY is shorter than %d bytes (recommended minimum)", config.MinSecretKeyLen),
			})
		}
	default:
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
	_, portStr, err := net.SplitHostPort(listen)
	if err != nil {
		ok = false
		checks = append(checks, DoctorCheck{
			Name:   "listen",
			Status: "fail",
			Detail: fmt.Sprintf("invalid OCTARQ_LISTEN %q: %v", listen, err),
		})
	} else if port, portErr := strconv.Atoi(portStr); portErr != nil || port < 0 || port > 65535 {
		ok = false
		checks = append(checks, DoctorCheck{
			Name:   "listen",
			Status: "fail",
			Detail: fmt.Sprintf("invalid OCTARQ_LISTEN port %q: must be between 0 and 65535", portStr),
		})
	} else {
		checks = append(checks, DoctorCheck{
			Name:   "listen",
			Status: "ok",
			Detail: fmt.Sprintf("listen address %s is valid", listen),
		})
	}

	if webhookListen := strings.TrimSpace(getenv("OCTARQ_WEBHOOK_LISTEN")); webhookListen != "" {
		if err := config.ValidateWebhookListen(listen, webhookListen); err != nil {
			ok = false
			checks = append(checks, DoctorCheck{
				Name:   "webhook_listen",
				Status: "fail",
				Detail: err.Error(),
			})
		} else {
			checks = append(checks, DoctorCheck{
				Name:   "webhook_listen",
				Status: "ok",
				Detail: fmt.Sprintf("webhook listen address %s is valid", webhookListen),
			})
		}
	}

	switch driver {
	case "sqlite", "sqlite3":
		dsn := rawDSN
		if dsn == "" {
			dsn = "octarq.db"
		}
		if dsn == ":memory:" || strings.HasPrefix(dsn, "file::memory:") {
			checks = append(checks, DoctorCheck{
				Name:   "database",
				Status: "ok",
				Detail: "sqlite in-memory mode",
			})
		} else {
			filePath := strings.TrimPrefix(dsn, "file:")
			if idx := strings.IndexByte(filePath, '?'); idx >= 0 {
				filePath = filePath[:idx]
			}
			if filePath == "" {
				ok = false
				checks = append(checks, DoctorCheck{
					Name:   "database",
					Status: "fail",
					Detail: fmt.Sprintf("invalid sqlite dsn %q", dsn),
				})
			} else {
				dir := filepath.Dir(filePath)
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
						Detail: fmt.Sprintf("sqlite path %s (directory ready)", filePath),
					})
				}
			}
		}
	case "postgres", "mysql":
		if rawDSN == "" {
			ok = false
			checks = append(checks, DoctorCheck{
				Name:   "database",
				Status: "fail",
				Detail: fmt.Sprintf("OCTARQ_DB_DSN is required for %s driver", driver),
			})
		} else {
			checks = append(checks, DoctorCheck{
				Name:   "database",
				Status: "ok",
				Detail: fmt.Sprintf("external driver %s configured", driver),
			})
		}
	default:
		ok = false
		checks = append(checks, DoctorCheck{
			Name:   "database",
			Status: "fail",
			Detail: fmt.Sprintf("unsupported OCTARQ_DB_DRIVER %q", driver),
		})
	}

	if envPath != "" {
		info, err := os.Stat(envPath)
		switch {
		case os.IsNotExist(err):
			checks = append(checks, DoctorCheck{
				Name:   "env_file",
				Status: "warn",
				Detail: fmt.Sprintf("%s not found (relying on process environment)", envPath),
			})
		case err != nil:
			ok = false
			checks = append(checks, DoctorCheck{
				Name:   "env_file",
				Status: "fail",
				Detail: fmt.Sprintf("failed to inspect %s: %v", envPath, err),
			})
		case info.IsDir():
			ok = false
			checks = append(checks, DoctorCheck{
				Name:   "env_file",
				Status: "fail",
				Detail: fmt.Sprintf("%s is a directory", envPath),
			})
		case info.Mode().Perm()&0o077 != 0:
			checks = append(checks, DoctorCheck{
				Name:   "env_file",
				Status: "warn",
				Detail: fmt.Sprintf("%s permissions %04o are too open (recommend 0600)", envPath, info.Mode().Perm()),
			})
		default:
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

	if redisURL == "" {
		checks = append(checks, DoctorCheck{
			Name:   "redis",
			Status: "ok",
			Detail: "not configured (running in SQLite-only mode)",
		})
	} else {
		u, err := url.Parse(redisURL)
		validScheme := err == nil && (u.Scheme == "redis" || u.Scheme == "rediss" || u.Scheme == "unix")
		hasTarget := err == nil && ((u.Scheme == "unix" && u.Path != "") || (u.Scheme != "unix" && u.Host != ""))
		if !validScheme || !hasTarget {
			ok = false
			checks = append(checks, DoctorCheck{
				Name:   "redis",
				Status: "fail",
				Detail: "invalid OCTARQ_REDIS_URL (expected redis, rediss, or unix URL)",
			})
		} else {
			checks = append(checks, DoctorCheck{
				Name:   "redis",
				Status: "ok",
				Detail: "OCTARQ_REDIS_URL configured",
			})
		}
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
