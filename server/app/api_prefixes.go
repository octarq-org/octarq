package app

import (
	"fmt"
	"strings"

	"github.com/octarq-org/octarq/server/plugin"
)

var reservedAPIPrefixes = []string{
	"/api/",
	"/auth/",
	"/admin/",
	"/instance/",
	"/status/",
	"/schemas/",
}

func collectAPIPrefixes(plugins []plugin.Plugin) ([]string, error) {
	type claimedPrefix struct {
		prefix string
		owner  string
	}
	var claimed []claimedPrefix
	var out []string

	for _, p := range plugins {
		provider, ok := p.(plugin.APIPrefixProvider)
		if !ok {
			continue
		}
		name := p.Name()
		for _, prefix := range provider.APIPrefixes() {
			if !strings.HasPrefix(prefix, "/") || !strings.HasSuffix(prefix, "/") {
				return nil, fmt.Errorf("plugin %q declared invalid API prefix %q: must start and end with '/'", name, prefix)
			}
			if prefix == "/" {
				return nil, fmt.Errorf("plugin %q declared invalid API prefix %q: root prefix is reserved", name, prefix)
			}
			for _, reserved := range reservedAPIPrefixes {
				if strings.HasPrefix(prefix, reserved) || strings.HasPrefix(reserved, prefix) {
					return nil, fmt.Errorf("plugin %q declared API prefix %q that overlaps core reserved prefix %q", name, prefix, reserved)
				}
			}
			for _, existing := range claimed {
				if strings.HasPrefix(prefix, existing.prefix) || strings.HasPrefix(existing.prefix, prefix) {
					return nil, fmt.Errorf("plugin %q declared API prefix %q that overlaps prefix %q owned by plugin %q", name, prefix, existing.prefix, existing.owner)
				}
			}
			claimed = append(claimed, claimedPrefix{prefix: prefix, owner: name})
			out = append(out, prefix)
		}
	}

	return out, nil
}
