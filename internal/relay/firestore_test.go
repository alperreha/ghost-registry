package relay

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alperreha/ghost-registry/internal/protocol"
)

func TestFirestoreEmulator(t *testing.T) {
	addr := os.Getenv("FIRESTORE_EMULATOR_HOST")
	if addr == "" {
		t.Skip("set FIRESTORE_EMULATOR_HOST to a local Firestore emulator")
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil || !protocol.Loopback(host) {
		t.Fatal("test requires loopback emulator")
	}
	t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", "")
	cfg := Config{Project: "demo-ghost-registry", TTL: time.Minute}
	db, err := openStore(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	uid, name := "uid-"+secret()[:10], "demo-"+secret()[:10]
	if err = db.register(ctx, uid, name); err != nil {
		t.Fatal(err)
	}
	if got, err := db.name(ctx, uid); err != nil || got != name {
		t.Fatal(got, err)
	}
	for _, pair := range [][2]string{{uid, name + "-other"}, {uid + "-other", name}} {
		if err = db.register(ctx, pair[0], pair[1]); !errors.Is(err, errTaken) {
			t.Fatalf("registration conflict: %v", err)
		}
	}
	s := Server{db: db, cfg: cfg}
	type result struct {
		c       connection
		key, pw string
		err     error
	}
	results := make(chan result, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() { c, key, pw, err := s.create(ctx, name); results <- result{c, key, pw, err} })
	}
	wg.Wait()
	a, b := <-results, <-results
	if a.err != nil {
		a, b = b, a
	}
	if a.err != nil || !errors.Is(b.err, errTaken) {
		t.Fatalf("expected a single winner: %v %v", a.err, b.err)
	}
	if a.c.CLIHash == a.key || a.c.DockerHash == a.pw {
		t.Fatal("raw credentials")
	}
	if _, err = s.consume(ctx, name, a.key); err != nil {
		t.Fatal(err)
	}
	if _, err = s.consume(ctx, name, a.key); !errors.Is(err, errMissing) {
		t.Fatal("key replay", err)
	}
	if id, err := s.authorize(ctx, name, a.pw); id != a.c.ID || err != nil {
		t.Fatal(id, err)
	}
	active, err := db.list(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, entry := range active {
		if entry.ID == a.c.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("active session missing")
	}
	if err = s.revoke(ctx, name, a.c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.authorize(ctx, name, a.pw); !errors.Is(err, errMissing) {
		t.Fatal("password replay", err)
	}
	next, _, _, err := s.create(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.revoke(ctx, name, a.c.ID); !errors.Is(err, errMissing) {
		t.Fatal("stale id revoked new connection")
	}
	if err = s.revoke(ctx, name, next.ID); err != nil {
		t.Fatal(err)
	}
}

func TestMismatchedProject(t *testing.T) {
	t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", `{"type":"service_account","project_id":"wrong-project"}`)
	if _, err := openStore(Config{Project: "expected-project"}); err == nil || !strings.Contains(err.Error(), "FIREBASE_PROJECT_ID") {
		t.Fatal(err)
	}
}
