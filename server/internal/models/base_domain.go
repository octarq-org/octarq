package models

import (
	"strings"

	"gorm.io/gorm"
)

const BaseDomainSetting = "base_domain"

const BaseDomainEnv = "OCTARQ_BASE_DOMAIN"

func BaseDomain(db *gorm.DB) string {
	return normalizeBaseDomain(resolveStoredSetting(db, BaseDomainSetting, BaseDomainEnv, false))
}

func normalizeBaseDomain(v string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(v)), ".")
}
