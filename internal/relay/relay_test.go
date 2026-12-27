package relay

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alperreha/ghost-registry/internal/protocol"
	"github.com/coder/websocket"
)

func demo(t *testing.T) *Server {
	t.Helper()
	s, err := New(Config{Demo: true, StaticDir: t.TempDir(), TTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.db.register(t.Context(), "local-demo", "alper"); err != nil {
		t.Fatal(err)
	}
	return s
}

func api(s *Server, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "http://localhost/api/"+path, nil)
	req.Header.Set("Authorization", "Bearer local-demo")
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}
func registry(s *Server, path, password string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "http://localhost/v2/"+path, nil)
	req.SetBasicAuth("alper", password)
	req.Header.Set("Cookie", "private")
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func TestExclusiveConnection(t *testing.T) {
	s := demo(t)
	var wg sync.WaitGroup
	outcomes := make(chan error, 16)
	for range cap(outcomes) {
		wg.Go(func() { _, _, _, err := s.create(t.Context(), "alper"); outcomes <- err })
	}
	wg.Wait()
	close(outcomes)
	successes := 0
	for err := range outcomes {
		if err == nil {
			successes++
		} else if !errors.Is(err, errTaken) {
			t.Fatal(err)
		}
	}
	if successes != 1 {
		t.Fatalf("created %d connections", successes)
	}
	if got := api(s, "POST", "connections"); got.Code != 409 {
		t.Fatal(got.Code)
	}
	if err := s.db.change(t.Context(), "alper", func(c connection) (connection, error) { c.Expires = time.Now().Unix() - 1; return c, nil }); err != nil {
		t.Fatal(err)
	}
	if got := api(s, "POST", "connections"); got.Code != 201 {
		t.Fatal(got.Code)
	}
}

func TestTunnel(t *testing.T) {
	s := demo(t)
	srv := httptest.NewTLSServer(s)
	defer srv.Close()
	c, key, pw, err := s.create(t.Context(), "alper")
	if err != nil {
		t.Fatal(err)
	}
	if key == pw || registry(s, "", key).Code != 401 || registry(s, "", pw).Code != 200 {
		t.Fatal("credentials not isolated")
	}
	if got := registry(s, "other/app/manifests/latest", pw); got.Code != 403 {
		t.Fatal(got.Code)
	}
	if got := registry(s, "alper/app/manifests/latest", pw); got.Code != 503 {
		t.Fatal(got.Code)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	dial := func() (*websocket.Conn, *http.Response, error) {
		return websocket.Dial(ctx, srv.URL+"/api/tunnel", &websocket.DialOptions{HTTPClient: srv.Client(), HTTPHeader: http.Header{"Authorization": {"Bearer " + key}, "X-Ghost-User": {"alper"}}})
	}
	ws, _, err := dial()
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	session, err := protocol.Tunnel(ctx, ws, false)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if _, resp, err := dial(); err == nil || resp == nil || resp.StatusCode != 401 {
		t.Fatal("key replay accepted")
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("sensitive headers forwarded")
		}
		w.Header().Set("Set-Cookie", "bad")
		w.Header().Set("Location", "https://other.invalid/")
		if r.URL.Path == "/images" {
			json.NewEncoder(w).Encode(protocol.Inventory{Images: []string{"test"}})
			return
		}
		io.WriteString(w, strings.Repeat("abc", 500000))
	})
	go http.Serve(session, handler)
	if got := api(s, "GET", "images"); got.Code != 200 || !strings.Contains(got.Body.String(), "test") {
		t.Fatal(got.Code)
	}
	got := registry(s, "alper/app/manifests/v1", pw)
	if got.Code != 200 || got.Body.Len() != 1500000 || got.Header().Get("Location") != "" || got.Header().Get("Set-Cookie") != "" {
		t.Fatal("invalid relay response", got.Code)
	}
	if got := api(s, "DELETE", "connections/"+c.ID); got.Code != 204 {
		t.Fatal(got.Code)
	}
	if registry(s, "", pw).Code != 401 {
		t.Fatal("password still valid")
	}
	select {
	case <-session.CloseChan():
	case <-ctx.Done():
		t.Fatal("tunnel not closed")
	}
}

func TestAccess(t *testing.T) {
	s := demo(t)
	req := httptest.NewRequest("GET", "http://localhost/api/me", nil)
	rr := httptest.NewRecorder()
	s.ServeHTTP(rr, req)
	if rr.Code != 401 {
		t.Fatal(rr.Code)
	}
	s.cfg.Demo = false
	if got := api(s, "GET", "admin/connections"); got.Code != 401 {
		t.Fatal(got.Code)
	}
}
