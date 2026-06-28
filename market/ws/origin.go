package ws

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const wsAllowedOriginsEnv = "WS_ALLOWED_ORIGINS"

func checkWebSocketOrigin(r *http.Request) bool {
	origin, ok := normalizeOrigin(r.Header.Get("Origin"), false)
	if !ok {
		return false
	}

	allowed, configured := allowedWebSocketOrigins(os.Getenv(wsAllowedOriginsEnv))
	if configured {
		_, ok := allowed[origin]
		return ok
	}

	return isDevelopmentOrigin(origin)
}

func allowedWebSocketOrigins(raw string) (map[string]struct{}, bool) {
	if strings.TrimSpace(raw) == "" {
		return nil, false
	}

	allowed := make(map[string]struct{})
	for _, item := range strings.Split(raw, ",") {
		origin, ok := normalizeOrigin(item, true)
		if ok {
			allowed[origin] = struct{}{}
		}
	}
	return allowed, true
}

func normalizeOrigin(raw string, allowTrailingSlash bool) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", false
	}
	if parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", false
	}
	if parsed.Path != "" && !(allowTrailingSlash && parsed.Path == "/") {
		return "", false
	}
	if !hasValidHostPort(parsed.Host, parsed.Port()) {
		return "", false
	}

	return strings.ToLower(parsed.Scheme + "://" + parsed.Host), true
}

func hasValidHostPort(host, port string) bool {
	if port != "" {
		value, err := strconv.Atoi(port)
		return err == nil && value > 0 && value <= 65535
	}

	if strings.HasPrefix(host, "[") {
		closing := strings.LastIndex(host, "]")
		return closing == len(host)-1
	}

	return !strings.Contains(host, ":")
}

func isDevelopmentOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}

	host := strings.ToLower(parsed.Hostname())
	if host == "localhost" {
		return true
	}

	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}
