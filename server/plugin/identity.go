package plugin

import (
	"errors"
	"strings"
)

const ProviderOIDC = "oidc"

type ExternalIdentity struct {
	Provider      string
	Issuer        string
	Subject       string
	Email         string
	OrgID         uint
	AllowJIT      bool
	JITRole       string
	MayCreateUser bool
}

func NormalizeIssuer(issuer string) string {
	return strings.TrimRight(strings.TrimSpace(issuer), "/")
}

var ErrLoginRegistrationDisabled = errors.New("registration disabled")

var ErrAccountLinkRequired = errors.New("account link required")

var (
	ErrLoginUserNotFound        = errors.New("login: user not found")
	ErrLoginEmailUnverified     = errors.New("login: email verification required")
	ErrLoginNoWorkspace         = errors.New("login: account has no workspace")
	ErrLoginVerifiedUnavailable = errors.New("login: verified login unavailable")
)

type AuthMethod struct {
	ID        string      `json:"id"`
	Label     string      `json:"label"`
	LoginURL  string      `json:"loginUrl"`
	IconKey   string      `json:"iconKey"`
	Available func() bool `json:"-"`
}
