package xtermjs

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// nopLogger satisfies Logger; only Warnf is ever called by checkOrigin.
type nopLogger struct{ Logger }

func (nopLogger) Warnf(string, ...interface{}) {}

func TestCheckOrigin(t *testing.T) {
	allowed := []string{"lab-1.netbrainlab.com", "localhost"}
	cases := []struct {
		name   string
		host   string
		origin string // "" = header absent
		want   bool
	}{
		{"missing origin", "lab-1.netbrainlab.com", "", false},
		{"other host", "lab-1.netbrainlab.com", "https://evil.example.com", false},
		{"other host same Host (old bug)", "evil.example.com", "https://evil.example.com", false},
		{"allowed host behind tunnel (https, no port)", "lab-1.netbrainlab.com", "https://lab-1.netbrainlab.com", true},
		{"allowed host behind Caddy :8443", "lab-1.netbrainlab.com:8443", "https://lab-1.netbrainlab.com:8443", true},
		{"allowed host plain http with port", "localhost:8080", "http://localhost:8080", true},
		{"case-insensitive", "lab-1.netbrainlab.com", "https://LAB-1.NetBrainLab.com", true},
		{"suffix trick", "lab-1.netbrainlab.com", "https://lab-1.netbrainlab.com.evil.com", false},
		{"origin null", "lab-1.netbrainlab.com", "null", false},
		{"garbage origin", "lab-1.netbrainlab.com", "://", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/xterm.js", nil)
			r.Host = c.host
			if c.origin != "" {
				r.Header.Set("Origin", c.origin)
			}
			up := getConnectionUpgrader(allowed, 1024, nopLogger{})
			if got := up.CheckOrigin(r); got != c.want {
				t.Fatalf("CheckOrigin(host=%q, origin=%q) = %v, want %v", c.host, c.origin, got, c.want)
			}
		})
	}
}
