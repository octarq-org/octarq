package plugin

import "strings"

func RouteKey(path string) string {
	key := strings.TrimSpace(path)
	if i := strings.IndexAny(key, "?#"); i >= 0 {
		key = strings.TrimSpace(key[:i])
	}
	key = "/" + strings.TrimLeft(key, "/")
	for len(key) > 1 && strings.HasSuffix(key, "/") {
		key = key[:len(key)-1]
	}
	return key
}
