package main

import (
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/alperreha/ghost-registry/internal/protocol"
	"github.com/alperreha/ghost-registry/internal/relay"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	demo := os.Getenv("GHOST_DEMO") == "1"
	addr := env("LISTEN_ADDR", "127.0.0.1:8080")
	cfg := relay.Config{
		Environment: env("APP_ENV", "dev"), MeasurementID: os.Getenv("FIREBASE_MEASUREMENT_ID"), StaticDir: env("STATIC_DIR", "web/dist"),
		Origin: strings.TrimRight(env("PUBLIC_URL", "http://localhost:8080"), "/"),
		Demo:   demo, Admins: strings.Split(os.Getenv("ADMIN_UIDS"), ","),
		Project: os.Getenv("FIREBASE_PROJECT_ID"), APIKey: os.Getenv("FIREBASE_API_KEY"), AppID: os.Getenv("FIREBASE_APP_ID"),
	}
	if cfg.Environment != "dev" && cfg.Environment != "prod" {
		log.Fatal("APP_ENV must be dev or prod")
	}
	if cfg.Environment == "prod" && (demo || os.Getenv("FIRESTORE_EMULATOR_HOST") != "") {
		log.Fatal("Production cannot use demo mode or the emulator")
	}
	if demo {
		cfg.Environment = "demo"
		cfg.MeasurementID = ""
	}
	cfg.AuthDomain = env("FIREBASE_AUTH_DOMAIN", cfg.Project+".firebaseapp.com")
	u, err := url.Parse(cfg.Origin)
	if err != nil || !protocol.ValidOrigin(u) {
		log.Fatal("PUBLIC_URL must be an HTTPS origin (HTTP only on loopback)")
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		log.Fatal(err)
	}
	if demo && (!protocol.Loopback(host) || !protocol.Loopback(u.Hostname())) {
		log.Fatal("GHOST_DEMO only supports loopback")
	}
	if !protocol.Loopback(host) && u.Scheme != "https" {
		log.Fatal("A public listener requires an HTTPS PUBLIC_URL and TLS termination")
	}
	if !demo && (cfg.Project == "" || cfg.APIKey == "" || cfg.AppID == "") {
		log.Fatal("Set FIREBASE_PROJECT_ID, FIREBASE_API_KEY and FIREBASE_APP_ID")
	}
	cfg.TTL, err = time.ParseDuration(env("CONNECTION_TTL", "30m"))
	if err != nil || cfg.TTL < time.Minute || cfg.TTL > time.Hour {
		log.Fatal("CONNECTION_TTL must be 1m to 1h")
	}
	app, err := relay.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	srv := http.Server{Addr: addr, Handler: app, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second, MaxHeaderBytes: 32 << 10}
	log.Printf("Listening at %s (public origin %s, environment=%s)", addr, cfg.Origin, cfg.Environment)
	log.Fatal(srv.ListenAndServe())
}
