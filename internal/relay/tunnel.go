package relay

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/alperreha/ghost-registry/internal/protocol"
	"github.com/coder/websocket"
)

type tunnel struct {
	transport *http.Transport
	cancel    context.CancelFunc
}

func (s *Server) lookup(id string) *tunnel {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tunnels[id]
}

func (s *Server) attach(w http.ResponseWriter, r *http.Request) {
	key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	name := r.Header.Get("X-Ghost-User")
	if !ok || len(key) != 64 || !protocol.Username.MatchString(name) || r.Header.Get("Origin") != "" || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		http.Error(w, "Invalid CLI handshake", 401)
		return
	}
	// Consume the one-time key atomically, even when two clients race.
	authCtx, finish := context.WithTimeout(r.Context(), 10*time.Second)
	grant, err := s.consume(authCtx, name, key)
	finish()
	if err != nil {
		if errors.Is(err, errMissing) {
			http.Error(w, "Invalid or used key", 401)
		} else {
			http.Error(w, "Database unavailable", 503)
		}
		return
	}
	id, exp := grant.ID, grant.Expires
	defer func() {
		s.mu.Lock()
		delete(s.tunnels, id)
		s.mu.Unlock()
		cleanup, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		_ = s.revoke(cleanup, name, id)
	}()
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ctx, cancel := context.WithDeadline(r.Context(), time.Unix(exp, 0))
	defer cancel()
	session, err := protocol.Tunnel(ctx, ws, true)
	if err != nil {
		return
	}
	defer session.Close()
	transport := &http.Transport{
		DialContext:        func(context.Context, string, string) (net.Conn, error) { return session.Open() },
		DisableCompression: true, IdleConnTimeout: 30 * time.Second, ResponseHeaderTimeout: 5 * time.Minute,
		MaxResponseHeaderBytes: 32 << 10, MaxConnsPerHost: 12,
	}
	defer transport.CloseIdleConnections()
	s.mu.Lock()
	s.tunnels[id] = &tunnel{transport, cancel}
	s.mu.Unlock()
	// A revoke may have arrived between consuming the key and upgrading.
	c, err := s.active(ctx, name)
	if err != nil || c == nil || c.ID != id {
		return
	}
	select {
	case <-session.CloseChan():
	case <-ctx.Done():
	}
}

// Use RoundTrip rather than a general reverse proxy. Only registry-specific
// headers cross the trust boundary. Never forward credentials, cookies or redirects.
func (s *Server) registry(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Docker-Distribution-API-Version", "registry/2.0")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	name, password, ok := r.BasicAuth()
	var id string
	err := errMissing
	if ok && protocol.Username.MatchString(name) {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		id, err = s.authorize(ctx, name, password)
		cancel()
	}
	if err != nil && !errors.Is(err, errMissing) {
		http.Error(w, "Database unavailable", 503)
		return
	}
	if err != nil {
		h.Set("WWW-Authenticate", `Basic realm="Ghost Registry"`)
		h.Set("Content-Type", "application/json")
		w.WriteHeader(401)
		io.WriteString(w, `{"errors":[{"code":"UNAUTHORIZED","message":"Authentication required"}]}`)
		return
	}
	path := r.URL.Path
	if path == "/v2/" || path == "/v2" {
		w.WriteHeader(200)
		return
	}
	_, _, _, ok = protocol.Parse(path, name)
	if !ok {
		http.Error(w, "Namespace or resource denied", 403)
		return
	}
	t := s.lookup(id)
	if t == nil {
		http.Error(w, "CLI offline", 503)
		return
	}
	out := r.Clone(r.Context())
	out.URL = &url.URL{Scheme: "http", Host: "cli", Path: path, RawQuery: r.URL.RawQuery}
	out.Host = "cli"
	out.RequestURI = ""
	out.Header = make(http.Header)
	out.Trailer = nil
	for _, k := range []string{"Range", "Content-Type", "Content-Range", "Accept"} {
		if v := r.Header.Get(k); v != "" {
			out.Header.Set(k, v)
		}
	}
	resp, err := t.transport.RoundTrip(out)
	if err != nil {
		http.Error(w, "Tunnel unavailable", 502)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || (resp.StatusCode >= 300 && resp.StatusCode < 400) {
		http.Error(w, "Unexpected tunnel response", 502)
		return
	}
	for _, k := range []string{"Content-Type", "Content-Length", "Content-Range", "Range", "Accept-Ranges", "Docker-Content-Digest", "Docker-Upload-Uuid"} {
		if v := resp.Header.Get(k); v != "" {
			h.Set(k, v)
		}
	}
	if loc := resp.Header.Get("Location"); loc != "" {
		if _, _, _, valid := protocol.Parse(loc, name); valid {
			h.Set("Location", loc)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if _, err = io.Copy(w, resp.Body); err != nil {
		panic(http.ErrAbortHandler)
	}
}
