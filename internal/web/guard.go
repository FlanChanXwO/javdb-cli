package web

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// interactiveMinInterval is the minimum gap between ad-hoc UI requests that hit
// JavDB. It is much shorter than the batch floor because a human clicking around
// is naturally slow, but it still stops a script or a burst of clicks from
// turning the browser UI into an unpaced crawler.
const interactiveMinInterval = 900 * time.Millisecond

// paceInteractive blocks until the next interactive request is allowed. The
// caller's context is honored so a closed tab does not hold the slot.
func (s *Server) paceInteractive(ctx context.Context) error {
	s.upstreamMu.Lock()
	defer s.upstreamMu.Unlock()
	if !s.lastUpstream.IsZero() {
		if wait := interactiveMinInterval - time.Since(s.lastUpstream); wait > 0 {
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	s.lastUpstream = time.Now()
	return nil
}

// paced wraps an interactive handler with the shared pacer.
func (s *Server) paced(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.paceInteractive(r.Context()); err != nil {
			return
		}
		h(w, r)
	}
}

func hostOnly(hostport string) string {
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		return strings.Trim(h, "[]")
	}
	return strings.Trim(hostport, "[]")
}

func isLoopbackHost(hostport string) bool {
	host := strings.ToLower(hostOnly(hostport))
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// hostAllowed accepts the loopback names plus the host the user explicitly bound
// to. A DNS-rebinding page resolves its own domain to 127.0.0.1, so its Host
// header is the attacker's name and is rejected here.
func (s *Server) hostAllowed(hostport string) bool {
	if isLoopbackHost(hostport) {
		return true
	}
	return s.listenHost != "" && strings.EqualFold(hostOnly(hostport), s.listenHost)
}

// originAllowed rejects cross-site writes. Browsers always send Origin for
// cross-origin POSTs, so a mismatching or foreign origin means a third-party
// page is trying to mutate local state. Missing Origin means a non-browser
// client (curl, CLI) and is allowed.
func originAllowed(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

// guard blocks DNS rebinding and cross-site state changes before any handler
// runs. The API is unauthenticated by design (it reuses the local login), so the
// Host/Origin check is the boundary that keeps it local.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hostAllowed(r.Host) {
			writeError(w, http.StatusForbidden, "host not allowed")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if !originAllowed(r) {
				writeError(w, http.StatusForbidden, "cross-origin request blocked")
				return
			}
			if ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type"))); ct != "" &&
				!strings.HasPrefix(ct, "application/json") {
				writeError(w, http.StatusUnsupportedMediaType, "content type must be application/json")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
