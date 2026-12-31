package origin

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllowed(t *testing.T) {
	const reqHost = "127.0.0.1:3737"
	cases := []struct {
		name   string
		origin string
		host   string
		want   bool
	}{
		{"empty origin (non-browser client)", "", reqHost, true},
		{"named localhost subdomain", "http://app.localhost", reqHost, true},
		{"app scheme on localhost", "app://localhost", reqHost, true},
		{"vite dev server localhost", "http://localhost:5173", reqHost, true},
		{"loopback ipv4 any port", "http://127.0.0.1:9000", reqHost, true},
		{"loopback ipv4 block", "http://127.0.0.2:8080", reqHost, true},
		{"loopback ipv6", "http://[::1]:5173", reqHost, true},
		{"https localhost", "https://localhost", reqHost, true},
		{"same-origin as request host", "http://127.0.0.1:3737", reqHost, true},
		{"malicious external site", "http://evil.com", reqHost, false},
		{"https external site", "https://evil.example.org", reqHost, false},
		{"lookalike subdomain of evil", "http://localhost.evil.com", reqHost, false},
		{"app scheme with a foreign host", "app://evil.example", reqHost, false},
		{"non-loopback lan ip", "http://192.168.1.50:3737", reqHost, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Allowed(tc.origin, tc.host))
		})
	}
}

func TestRegression_Allowed_DNSNameShapedLikeLoopbackIsRefused(t *testing.T) {
	for _, o := range []string{"http://127.evil.com", "https://127.0.0.1.evil.com:5173"} {
		if Allowed(o, "127.0.0.1:3737") {
			t.Fatalf("Allowed(%q) = true, want false: a DNS name is never loopback", o)
		}
	}
}

func TestAllowed_EnvAllowlist(t *testing.T) {
	const prodOrigin = "https://app.crowbar.example"
	if Allowed(prodOrigin, "") {
		t.Fatalf("expected %q rejected before env allowlist set", prodOrigin)
	}
	t.Setenv(EnvAllowedOrigins, "https://other.example, "+prodOrigin)
	if !Allowed(prodOrigin, "") {
		t.Fatalf("expected %q allowed via CROWBAR_ALLOWED_ORIGINS", prodOrigin)
	}
	if Allowed("https://not-listed.example", "") {
		t.Fatalf("origin not in the env allowlist must stay rejected")
	}
}
