package relay

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/alperreha/ghost-registry/internal/protocol"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/gofiber/fiber/v3/middleware/static"
)

type Config struct {
	Environment, MeasurementID, StaticDir, Origin string
	Project, AuthDomain, APIKey, AppID            string
	Admins                                        []string
	TTL                                           time.Duration
	Demo                                          bool
}

type Server struct {
	cfg      Config
	db       store
	verifier *oidc.IDTokenVerifier
	mu       sync.Mutex
	tunnels  map[string]*tunnel
	web      http.Handler
}

func New(cfg Config) (*Server, error) {
	db, err := openStore(cfg)
	if err != nil {
		return nil, err
	}
	s := &Server{db: db, cfg: cfg, tunnels: map[string]*tunnel{}}
	keys := oidc.NewRemoteKeySet(context.Background(), "https://www.googleapis.com/service_accounts/v1/jwk/securetoken@system.gserviceaccount.com")
	s.verifier = oidc.NewVerifier("https://securetoken.google.com/"+cfg.Project, keys, &oidc.Config{ClientID: cfg.Project, SupportedSigningAlgs: []string{"RS256"}})
	app := fiber.New(fiber.Config{BodyLimit: 16384, Immutable: true, ErrorHandler: func(c fiber.Ctx, err error) error {
		var e *fiber.Error
		if errors.As(err, &e) {
			return c.Status(e.Code).JSON(fiber.Map{"error": e.Message})
		}
		log.Print(err)
		return c.Status(500).JSON(fiber.Map{"error": "Internal server error"})
	}})
	app.Get("/healthz", func(c fiber.Ctx) error { return c.SendString("ok") })
	app.Get("/api/config", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"origin": cfg.Origin, "demo": cfg.Demo, "environment": cfg.Environment, "firebase": fiber.Map{"apiKey": cfg.APIKey, "appId": cfg.AppID, "measurementId": cfg.MeasurementID, "projectId": cfg.Project, "authDomain": cfg.AuthDomain}})
	})
	api := app.Group("/api", s.authenticate)
	api.Get("/me", s.me)
	api.Post("/account", s.register)
	api.Post("/connections", s.connect)
	api.Delete("/connections/:id", s.remove)
	api.Get("/images", s.images)
	api.Get("/admin/connections", s.admin)
	app.Use("/api", func(c fiber.Ctx) error { return fiber.ErrNotFound })
	app.Use(static.New(cfg.StaticDir))
	s.web = adaptor.FiberApp(app)
	return s, nil
}

func (s *Server) Close() error {
	s.mu.Lock()
	for _, t := range s.tunnels {
		t.cancel()
	}
	s.mu.Unlock()
	return s.db.Close()
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if s.cfg.Demo && !protocol.Loopback((&url.URL{Host: r.Host}).Hostname()) {
		http.Error(w, "Demo host must be loopback", 403)
		return
	}
	if s.cfg.Environment != "prod" {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	}
	path := r.URL.Path
	if strings.HasPrefix(strings.ToLower(path), "/api/") || strings.HasPrefix(path, "/v2") {
		w.Header().Set("Cache-Control", "no-store")
	}
	switch {
	case path == "/api/tunnel":
		s.attach(w, r)
	case path == "/v2" || strings.HasPrefix(path, "/v2/"):
		s.registry(w, r)
	default:
		s.web.ServeHTTP(w, r)
	}
}

func (s *Server) authenticate(c fiber.Ctx) error {
	raw, ok := strings.CutPrefix(c.Get("Authorization"), "Bearer ")
	if !ok || raw == "" {
		return fiber.ErrUnauthorized
	}
	var u user
	if s.cfg.Demo {
		if raw != "local-demo" {
			return fiber.ErrUnauthorized
		}
		u = user{UID: "local-demo", Email: "demo@localhost", Admin: true}
	} else {
		ctx, cancel := context.WithTimeout(c.Context(), 8*time.Second)
		defer cancel()
		token, err := s.verifier.Verify(ctx, raw)
		if err != nil {
			return fiber.ErrUnauthorized
		}
		var claims struct {
			Email    string `json:"email"`
			Auth     int64  `json:"auth_time"`
			Firebase struct {
				Provider string `json:"sign_in_provider"`
			} `json:"firebase"`
		}
		now := time.Now()
		if token.Claims(&claims) != nil || token.Subject == "" || strings.Contains(token.Subject, "/") || token.Subject == "." || token.Subject == ".." || len(token.Subject) > 128 ||
			token.IssuedAt.IsZero() || token.IssuedAt.After(now) || claims.Auth <= 0 || claims.Auth > now.Unix() ||
			(claims.Firebase.Provider != "google.com" && claims.Firebase.Provider != "github.com") {
			return fiber.ErrUnauthorized
		}
		u.UID, u.Email = token.Subject, claims.Email
		for _, id := range s.cfg.Admins {
			if u.UID == strings.TrimSpace(id) {
				u.Admin = true
			}
		}
	}
	ctx, cancel := context.WithTimeout(c.Context(), 15*time.Second)
	defer cancel()
	c.SetContext(ctx)
	name, err := s.db.name(ctx, u.UID)
	if err != nil {
		return err
	}
	u.Name = name
	c.Locals("user", u)
	return c.Next()
}

func (s *Server) me(c fiber.Ctx) error {
	u := c.Locals("user").(user)
	conn, err := s.active(c.Context(), u.Name)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"user": u, "connection": conn})
}

func (s *Server) register(c fiber.Ctx) error {
	u := c.Locals("user").(user)
	var input struct {
		Username string `json:"username"`
	}
	if json.Unmarshal(c.Body(), &input) != nil || !protocol.Username.MatchString(input.Username) {
		return fiber.NewError(400, "Use 3–30 lowercase letters, numbers or hyphens. Start with a letter and end with a letter or number.")
	}
	err := s.db.register(c.Context(), u.UID, input.Username)
	if errors.Is(err, errTaken) {
		return fiber.NewError(409, "This username or account is already registered.")
	}
	if err != nil {
		return err
	}
	return c.SendStatus(201)
}

func (s *Server) connect(c fiber.Ctx) error {
	u := c.Locals("user").(user)
	if u.Name == "" {
		return fiber.ErrForbidden
	}
	conn, key, pw, err := s.create(c.Context(), u.Name)
	if errors.Is(err, errTaken) {
		return fiber.NewError(409, "An active connection already exists. Revoke it first.")
	}
	if err != nil {
		return err
	}
	return c.Status(201).JSON(fiber.Map{"connection": conn, "key": key, "password": pw})
}

func (s *Server) remove(c fiber.Ctx) error {
	u := c.Locals("user").(user)
	id := c.Params("id")
	name, _, ok := strings.Cut(id, ".")
	if !ok || !protocol.Username.MatchString(name) || (!u.Admin && u.Name != name) {
		return fiber.ErrNotFound
	}
	err := s.revoke(c.Context(), name, id)
	if errors.Is(err, errMissing) {
		return fiber.ErrNotFound
	}
	if err != nil {
		return err
	}
	if t := s.lookup(id); t != nil {
		t.cancel()
	}
	return c.SendStatus(204)
}

func (s *Server) images(c fiber.Ctx) error {
	u := c.Locals("user").(user)
	conn, err := s.active(c.Context(), u.Name)
	if err != nil {
		return err
	}
	if conn == nil {
		return fiber.NewError(409, "Create a connection first.")
	}
	t := s.lookup(conn.ID)
	if t == nil {
		return fiber.NewError(409, "Waiting for the CLI to connect.")
	}
	ctx, cancel := context.WithTimeout(c.Context(), 15*time.Second)
	defer cancel()
	r, _ := http.NewRequestWithContext(ctx, "GET", "http://cli/images", nil)
	resp, err := t.transport.RoundTrip(r)
	if err != nil {
		return fiber.ErrBadGateway
	}
	defer resp.Body.Close()
	var inventory protocol.Inventory
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&inventory) != nil {
		return fiber.NewError(502, "Cannot list images. Check Docker on the connected machine.")
	}
	return c.JSON(inventory)
}

func (s *Server) admin(c fiber.Ctx) error {
	if !c.Locals("user").(user).Admin {
		return fiber.ErrForbidden
	}
	list, err := s.db.list(c.Context())
	if err != nil {
		return err
	}
	for i := range list {
		list[i].Online = s.lookup(list[i].ID) != nil
	}
	return c.JSON(list)
}
