package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

var layeredKeys = []struct {
	Env  string
	Path string
}{
	{"OCTARQ_LISTEN", "listen"},
	{"OCTARQ_WEBHOOK_LISTEN", "webhook_listen"},
	{"OCTARQ_DB_DRIVER", "db.driver"},
	{"OCTARQ_DB_DSN", "db.dsn"},
	{"OCTARQ_SECRET_KEY", "secret.key"},
	{"OCTARQ_ADMIN_USER", "admin.user"},
	{"OCTARQ_ADMIN_PASSWORD", "admin.password"},
	{"OCTARQ_STORAGE_DIR", "storage.dir"},
	{"OCTARQ_TRUST_PROXY", "trust.proxy"},
	{"OCTARQ_ALLOW_PRIVATE_WEBHOOKS", "webhooks.allow_private"},
	{"OCTARQ_ALLOW_PRIVATE_SMTP", "smtp.allow_private"},
	{"OCTARQ_GEOIP_DB", "geoip.db"},
	{"OCTARQ_REDIS_URL", "redis.url"},
	{"OCTARQ_CORS_ORIGINS", "cors.origins"},
	{"OCTARQ_DEV_WEB_PROXY", "dev.web_proxy"},
	{"OCTARQ_DEV_MOUNT_PROXY", "dev.mount_proxy"},
	{"OCTARQ_LOG_LEVEL", "log.level"},
	{"OCTARQ_RATELIMIT_AUTH_RPM", "ratelimit.auth_rpm"},
	{"OCTARQ_RATELIMIT_API_RPM", "ratelimit.api_rpm"},
	{"OCTARQ_LOGIN_MAX_FAILS", "login.max_fails"},
	{"OCTARQ_LOGIN_ACCOUNT_MAX_FAILS", "login.account_max_fails"},
	{"OCTARQ_LOGIN_WINDOW", "login.window"},
	{"OCTARQ_OTEL_ENABLED", "otel.enabled"},
	{"OTEL_EXPORTER_OTLP_ENDPOINT", "otel.endpoint"},
	{"OTEL_SERVICE_NAME", "otel.service_name"},
	{"OTEL_TRACES_EXPORTER", "otel.traces_exporter"},
	{"OTEL_METRICS_EXPORTER", "otel.metrics_exporter"},
	{"OTEL_TRACES_SAMPLER", "otel.traces_sampler"},
	{"OTEL_EXPORTER_OTLP_INSECURE", "otel.insecure"},
	{"OCTARQ_METRICS_ENABLED", "metrics.enabled"},
	{"OCTARQ_METRICS_TOKEN", "metrics.token"},
	{"OCTARQ_BACKUP_S3_ENDPOINT", "backup.s3.endpoint"},
	{"OCTARQ_BACKUP_S3_BUCKET", "backup.s3.bucket"},
	{"OCTARQ_BACKUP_S3_ACCESS_KEY", "backup.s3.access_key"},
	{"OCTARQ_BACKUP_S3_SECRET_KEY", "backup.s3.secret_key"},
	{"OCTARQ_BACKUP_S3_REGION", "backup.s3.region"},
	{"OCTARQ_BACKUP_RETENTION_DAYS", "backup.retention_days"},
	{"OCTARQ_BACKUP_CRON", "backup.cron"},
}

type LoadOptions struct {
	DotEnvPath string
	YAMLPath   string
	Overrides  map[string]string
}

func Resolve(opts LoadOptions) (map[string]string, error) {
	k := koanf.New(".")

	if opts.YAMLPath != "" {
		if err := k.Load(file.Provider(opts.YAMLPath), yaml.Parser()); err != nil {
			return nil, fmt.Errorf("load YAML config %q: %w", opts.YAMLPath, err)
		}
	}

	if opts.DotEnvPath != "" {
		if err := loadDotEnv(opts.DotEnvPath); err != nil {
			return nil, fmt.Errorf("loading %s: %w", opts.DotEnvPath, err)
		}
	}

	values := make(map[string]string, len(layeredKeys))
	for _, key := range layeredKeys {
		if opts.YAMLPath != "" && k.Exists(key.Path) {
			values[key.Env] = k.String(key.Path)
		}
		if v, ok := os.LookupEnv(key.Env); ok {
			values[key.Env] = v
		}
		if opts.Overrides != nil {
			if v, ok := opts.Overrides[key.Env]; ok {
				values[key.Env] = v
			}
		}
	}
	return values, nil
}

func LoadWithOptions(opts LoadOptions) (*Config, error) {
	values, err := Resolve(opts)
	if err != nil {
		return nil, err
	}
	return buildFromValues(values)
}

func valueOf(values map[string]string, key, def string) string {
	if v, ok := values[key]; ok {
		return v
	}
	return def
}

func (c *Config) parseLoginBudgets(get func(key, def string) string) error {
	c.LoginMaxFails = DefaultLoginMaxFails
	if raw := strings.TrimSpace(get("OCTARQ_LOGIN_MAX_FAILS", "")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return fmt.Errorf("OCTARQ_LOGIN_MAX_FAILS must be a positive whole number, got %q", raw)
		}
		c.LoginMaxFails = n
	}
	c.LoginAccountMaxFails = DefaultLoginAccountMaxFails
	if raw := strings.TrimSpace(get("OCTARQ_LOGIN_ACCOUNT_MAX_FAILS", "")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return fmt.Errorf("OCTARQ_LOGIN_ACCOUNT_MAX_FAILS must be a positive whole number, got %q", raw)
		}
		c.LoginAccountMaxFails = n
	}
	c.LoginWindow = DefaultLoginWindow
	if raw := strings.TrimSpace(get("OCTARQ_LOGIN_WINDOW", "")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return fmt.Errorf("OCTARQ_LOGIN_WINDOW must be a positive duration such as 15m, got %q", raw)
		}
		c.LoginWindow = d
	}
	return nil
}

func buildFromValues(values map[string]string) (*Config, error) {
	get := func(key, def string) string { return valueOf(values, key, def) }
	c := &Config{
		Listen:        get("OCTARQ_LISTEN", ":8080"),
		WebhookListen: strings.TrimSpace(get("OCTARQ_WEBHOOK_LISTEN", "")),
		DBDriver:      get("OCTARQ_DB_DRIVER", "sqlite"),
		DBDSN:         get("OCTARQ_DB_DSN", "octarq.db"),
		SecretKey:     get("OCTARQ_SECRET_KEY", ""),
		AdminUser:     get("OCTARQ_ADMIN_USER", "admin"),
		AdminPassword: get("OCTARQ_ADMIN_PASSWORD", ""),
		StorageDir:    get("OCTARQ_STORAGE_DIR", "./data/storage"),

		TrustProxy: strings.EqualFold(strings.TrimSpace(get("OCTARQ_TRUST_PROXY", "")), "true") || strings.TrimSpace(get("OCTARQ_TRUST_PROXY", "")) == "1",

		AllowPrivateWebhooks: strings.EqualFold(strings.TrimSpace(get("OCTARQ_ALLOW_PRIVATE_WEBHOOKS", "")), "true") || strings.TrimSpace(get("OCTARQ_ALLOW_PRIVATE_WEBHOOKS", "")) == "1",

		AllowPrivateSMTP: strings.EqualFold(strings.TrimSpace(get("OCTARQ_ALLOW_PRIVATE_SMTP", "")), "true") || strings.TrimSpace(get("OCTARQ_ALLOW_PRIVATE_SMTP", "")) == "1",

		GeoIPDB:  get("OCTARQ_GEOIP_DB", ""),
		RedisURL: get("OCTARQ_REDIS_URL", ""),

		PublicCORSOrigins: get("OCTARQ_CORS_ORIGINS", ""),

		DevWebProxy:   get("OCTARQ_DEV_WEB_PROXY", ""),
		DevMountProxy: get("OCTARQ_DEV_MOUNT_PROXY", ""),

		LogLevel: normalizeLogLevel(get("OCTARQ_LOG_LEVEL", "info")),

		OTelEnabled:         strings.EqualFold(strings.TrimSpace(get("OCTARQ_OTEL_ENABLED", "")), "true") || strings.TrimSpace(get("OCTARQ_OTEL_ENABLED", "")) == "1",
		OTelEndpoint:        get("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
		OTelServiceName:     get("OTEL_SERVICE_NAME", DefaultAppName),
		OTelTracesExporter:  get("OTEL_TRACES_EXPORTER", "otlp"),
		OTelMetricsExporter: get("OTEL_METRICS_EXPORTER", "prometheus"),
		OTelSampler:         get("OTEL_TRACES_SAMPLER", "parentbased_always_on"),
		OTelInsecure:        strings.EqualFold(strings.TrimSpace(get("OTEL_EXPORTER_OTLP_INSECURE", "")), "true") || strings.TrimSpace(get("OTEL_EXPORTER_OTLP_INSECURE", "")) == "1",
		MetricsEnabled:      !strings.EqualFold(strings.TrimSpace(get("OCTARQ_METRICS_ENABLED", "true")), "false") && strings.TrimSpace(get("OCTARQ_METRICS_ENABLED", "true")) != "0",
		MetricsToken:        get("OCTARQ_METRICS_TOKEN", ""),

		BackupS3Endpoint:    get("OCTARQ_BACKUP_S3_ENDPOINT", ""),
		BackupS3Bucket:      get("OCTARQ_BACKUP_S3_BUCKET", ""),
		BackupS3AccessKey:   get("OCTARQ_BACKUP_S3_ACCESS_KEY", ""),
		BackupS3SecretKey:   get("OCTARQ_BACKUP_S3_SECRET_KEY", ""),
		BackupS3Region:      get("OCTARQ_BACKUP_S3_REGION", "auto"),
		BackupRetentionDays: 30,
		BackupCron:          get("OCTARQ_BACKUP_CRON", "0 3 * * *"),
	}
	if c.BackupS3Region == "" {
		c.BackupS3Region = "auto"
	}
	if c.BackupCron == "" {
		c.BackupCron = "0 3 * * *"
	}
	if daysStr := get("OCTARQ_BACKUP_RETENTION_DAYS", ""); daysStr != "" {
		if d, err := strconv.Atoi(strings.TrimSpace(daysStr)); err == nil && d > 0 {
			c.BackupRetentionDays = d
		}
	}
	if err := c.parseLoginBudgets(get); err != nil {
		return nil, err
	}
	if err := c.parseRateLimits(get); err != nil {
		return nil, err
	}
	if c.DBDriver != "sqlite" && c.DBDriver != "postgres" && c.DBDriver != "mysql" {
		return nil, fmt.Errorf("OCTARQ_DB_DRIVER must be sqlite, postgres, or mysql, got %q", c.DBDriver)
	}
	if c.LogLevel != "info" && !validLogLevels[c.LogLevel] {
		return nil, fmt.Errorf("OCTARQ_LOG_LEVEL must be debug, info, warn or error, got %q", c.LogLevel)
	}
	if c.WebhookListen != "" {
		if err := ValidateWebhookListen(c.Listen, c.WebhookListen); err != nil {
			return nil, err
		}
	}
	if err := c.ensureAutoSecrets(); err != nil {
		return nil, err
	}
	if c.SecretKey == "" {
		return nil, fmt.Errorf("OCTARQ_SECRET_KEY is required (used for sessions and credential encryption)")
	}

	if c.AdminPassword == "" {
		return nil, fmt.Errorf("OCTARQ_ADMIN_PASSWORD is required")
	}
	if len(c.AdminPassword) < MinAdminPasswordLen {
		return nil, fmt.Errorf("OCTARQ_ADMIN_PASSWORD must be at least %d characters", MinAdminPasswordLen)
	}
	if len(c.SecretKey) < MinSecretKeyLen {
		if c.Provisioned() {
			return nil, fmt.Errorf("OCTARQ_SECRET_KEY must be at least %d bytes when octarq is pointed at provisioned infrastructure (%s)", MinSecretKeyLen, c.provisionedBecause())
		}
		slog.Warn("OCTARQ_SECRET_KEY is shorter than the recommended minimum; generate one with `openssl rand -hex 32` before production", "length", len(c.SecretKey), "min_length", MinSecretKeyLen)
	}
	return c, nil
}

func (c *Config) parseRateLimits(get func(key, def string) string) error {
	c.RateLimitAuthRPM = DefaultAuthRPM
	if raw := strings.TrimSpace(get("OCTARQ_RATELIMIT_AUTH_RPM", "")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return fmt.Errorf("OCTARQ_RATELIMIT_AUTH_RPM must be a positive whole number, got %q", raw)
		}
		c.RateLimitAuthRPM = n
	}
	c.RateLimitAPIRPM = DefaultAPIRPM
	if raw := strings.TrimSpace(get("OCTARQ_RATELIMIT_API_RPM", "")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return fmt.Errorf("OCTARQ_RATELIMIT_API_RPM must be a positive whole number, got %q", raw)
		}
		c.RateLimitAPIRPM = n
	}
	return nil
}
