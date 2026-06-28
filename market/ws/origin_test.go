package ws

import (
	"net/http/httptest"
	"testing"
)

func TestCheckWebSocketOriginAllowsDevelopmentLoopbackOrigins(t *testing.T) {
	t.Setenv(wsAllowedOriginsEnv, "")

	tests := []string{
		"http://localhost",
		"http://localhost:3000",
		"https://localhost:8443",
		"http://127.0.0.1:5173",
		"http://[::1]:8080",
		"http://0.0.0.0:9000",
	}

	for _, origin := range tests {
		t.Run(origin, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/ws", nil)
			req.Header.Set("Origin", origin)
			if !checkWebSocketOrigin(req) {
				t.Fatalf("expected development origin %q to be allowed", origin)
			}
		})
	}
}

func TestCheckWebSocketOriginRejectsRemoteOriginsByDefault(t *testing.T) {
	t.Setenv(wsAllowedOriginsEnv, "")

	tests := []string{
		"https://evil.example.com",
		"https://127.0.0.1.evil.com",
	}

	for _, origin := range tests {
		t.Run(origin, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/ws", nil)
			req.Header.Set("Origin", origin)
			if checkWebSocketOrigin(req) {
				t.Fatalf("expected remote origin %q to be rejected", origin)
			}
		})
	}
}

func TestCheckWebSocketOriginRejectsMalformedOrigins(t *testing.T) {
	t.Setenv(wsAllowedOriginsEnv, "")

	tests := []string{
		"",
		"null",
		"://not-valid",
		"ftp://localhost",
		"http://localhost:3000/path",
		"http://localhost:3000?debug=true",
		"http://localhost:3000#fragment",
		"http://localhost:notaport",
		"http://localhost:99999",
		"http://::1",
		"http://[::1]:notaport",
	}

	for _, origin := range tests {
		t.Run(origin, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/ws", nil)
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			if checkWebSocketOrigin(req) {
				t.Fatalf("expected malformed origin %q to be rejected", origin)
			}
		})
	}
}

func TestCheckWebSocketOriginUsesExplicitAllowlist(t *testing.T) {
	t.Setenv(wsAllowedOriginsEnv, "https://app.example.com, https://admin.example.com/")

	tests := []struct {
		name    string
		origin  string
		allowed bool
	}{
		{"primary", "https://app.example.com", true},
		{"secondary normalizes trailing slash", "https://admin.example.com", true},
		{"remote", "https://evil.example.com", false},
		{"development origin not implicit", "http://localhost:3000", false},
		{"missing origin", "", false},
		{"same host with path", "https://app.example.com/path", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/ws", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if got := checkWebSocketOrigin(req); got != tt.allowed {
				t.Fatalf("expected allowed=%v for origin %q, got %v", tt.allowed, tt.origin, got)
			}
		})
	}
}

func TestAllowedWebSocketOriginsIgnoresInvalidEntries(t *testing.T) {
	allowed, configured := allowedWebSocketOrigins("https://app.example.com, ftp://localhost, http://localhost:bad")
	if !configured {
		t.Fatal("expected allowlist to be considered configured")
	}
	if _, ok := allowed["https://app.example.com"]; !ok {
		t.Fatal("expected valid origin to be present")
	}
	if len(allowed) != 1 {
		t.Fatalf("expected only one valid origin, got %d: %v", len(allowed), allowed)
	}
}
