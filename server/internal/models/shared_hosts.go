package models

import (
	"strings"

	"github.com/octarq-org/octarq/server/pkg/hostlist"

	"gorm.io/gorm"
)

const SharedHostsSetting = "shared_hosts"

const SharedHostsEnv = "OCTARQ_SHARED_HOSTS"

func SharedHosts(db *gorm.DB) []string {
	raw := resolveStoredSetting(db, SharedHostsSetting, SharedHostsEnv, true)
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return ParseSharedHosts(raw)
}

func ParseSharedHosts(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == ' ' || r == '\t'
	})
	seen := make(map[string]bool)
	var out []string
	for _, f := range fields {
		norm := normalizeHost(f)
		if norm != "" && !seen[norm] {
			seen[norm] = true
			out = append(out, norm)
		}
	}
	return out
}

func normalizeHost(host string) string {
	return hostlist.NormalizeHost(host)
}
