package local

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPushPermissionsAndDigest(t *testing.T) {
	g := New(t.TempDir(), "example.com", "alper")
	call := func(method, path, body string, code int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		g.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != code {
			t.Fatalf("%s %s: %d != %d", method, path, w.Code, code)
		}
		return w
	}
	upload := "/v2/alper/app/blobs/uploads/"
	call("POST", upload, "", 403)
	g.Push = true
	for _, p := range []string{"/v2/other/app/manifests/latest", "/v2/alper/../other/manifests/v1", "/v2/alper/app/manifests/-a", "/containers/json"} {
		call("GET", p, "", 403)
	}
	loc := call("POST", upload, "", 202).Header().Get("Location")
	call("PATCH", loc, "abc", 202)
	call("PUT", loc+"?digest="+digest(nil), "", 400)
	loc = call("POST", upload, "", 202).Header().Get("Location")
	call("PATCH", loc, "abc", 202)
	path := call("PUT", loc+"?digest="+digest([]byte("abcd")), "d", 201).Header().Get("Location")
	if body := call("GET", path, "", 200).Body.String(); body != "abcd" {
		t.Fatal(body)
	}
}
