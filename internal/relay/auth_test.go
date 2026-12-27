package relay

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// Use a local signing key so that verification doesn't depend on a Firebase project.
func TestFirebaseIdentity(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	const iss = "https://securetoken.google.com/unit-test"
	s := demo(t)
	s.cfg.Demo = false
	s.cfg.Admins = []string{"owner"}
	s.verifier = oidc.NewVerifier(iss, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}}, &oidc.Config{ClientID: "unit-test"})
	encode := base64.RawURLEncoding.EncodeToString
	now := time.Now().Unix()
	token := func(uid, provider, aud string, expiry int64) string {
		data, _ := json.Marshal(map[string]any{
			"iss": iss, "sub": uid, "aud": aud, "iat": now, "exp": expiry, "auth_time": now,
			"firebase": map[string]string{"sign_in_provider": provider},
		})
		body := encode([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + encode(data)
		sum := sha256.Sum256([]byte(body))
		sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
		if err != nil {
			t.Fatal(err)
		}
		return body + "." + encode(sig)
	}
	req := func(method, path, auth string, want int) {
		t.Helper()
		r := httptest.NewRequest(method, "http://localhost/api/"+path, strings.NewReader(`{"username":"guest"}`))
		r.Header.Set("Authorization", "Bearer "+auth)
		rr := httptest.NewRecorder()
		s.ServeHTTP(rr, r)
		if rr.Code != want {
			t.Errorf("%s got %d want %d", path, rr.Code, want)
		}
	}
	owner := token("owner", "google.com", "unit-test", now+600)
	guest := token("guest", "github.com", "unit-test", now+600)
	req("GET", "admin/connections", owner, 200)
	req("GET", "admin/connections", guest, 403)
	req("POST", "account", guest, 201)
	req("GET", "me", guest+"x", 401)
	req("GET", "me", token("guest", "google.com", "another-project", now+600), 401)
	req("GET", "me", token("guest", "password", "unit-test", now+600), 401)
	req("GET", "me", token("guest", "google.com", "unit-test", now-1), 401)
	c, _, _, err := s.create(t.Context(), "alper")
	if err != nil {
		t.Fatal(err)
	}
	req("DELETE", "connections/"+c.ID, guest, 404)
	req("DELETE", "connections/"+c.ID, owner, 204)
}
