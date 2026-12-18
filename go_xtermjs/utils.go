package xtermjs

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gorilla/websocket"
)

func getConnectionUpgrader(
	allowedHostnames []string,
	maxBufferSizeBytes int,
	logger Logger,
) websocket.Upgrader {
	return websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return checkOrigin(r, allowedHostnames, logger)
		},
		HandshakeTimeout: 0,
		ReadBufferSize:   maxBufferSizeBytes,
		WriteBufferSize:  maxBufferSizeBytes,
	}
}

// checkOrigin accepts a WebSocket upgrade only when the Origin header names one
// of the allowed hostnames. Scheme and port are ignored, so it works behind
// Caddy on :8443 and behind the Cloudflare tunnel (https, default port).
// A missing or unparsable Origin is refused: browsers always send Origin on a
// WebSocket handshake, so only non-browser clients omit it.
func checkOrigin(r *http.Request, allowedHostnames []string, logger Logger) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		logger.Warnf("rejected websocket upgrade: missing Origin header (host '%s')", r.Host)
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" {
		logger.Warnf("rejected websocket upgrade: invalid Origin '%s'", origin)
		return false
	}
	originHostname := u.Hostname()
	for _, allowedHostname := range allowedHostnames {
		if strings.EqualFold(originHostname, allowedHostname) {
			return true
		}
	}
	logger.Warnf("rejected websocket upgrade: Origin hostname '%s' not in allowed hostnames ('%s')",
		originHostname, strings.Join(allowedHostnames, "', '"))
	return false
}
