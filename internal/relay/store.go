package relay

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

type user struct {
	UID   string `json:"uid"`
	Name  string `json:"username"`
	Email string `json:"email"`
	Admin bool   `json:"admin"`
}

type connection struct {
	ID         string `json:"id" firestore:"id"`
	Name       string `json:"username" firestore:"username"`
	Expires    int64  `json:"expires" firestore:"expires"`
	Online     bool   `json:"online" firestore:"-"`
	CLIHash    string `json:"-" firestore:"cliHash,omitempty"`
	DockerHash string `json:"-" firestore:"dockerHash"`
}

func (c connection) live() bool { return c.ID != "" && c.Expires > time.Now().Unix() }

// A mutation is retried by Firestore on contention. It must have no external
// side effects. Returning an empty connection deletes the current document.
type mutation func(connection) (connection, error)
type store interface {
	name(context.Context, string) (string, error)
	register(context.Context, string, string) error
	get(context.Context, string) (connection, error)
	change(context.Context, string, mutation) error
	list(context.Context) ([]connection, error)
	Close() error
}

var errTaken = errors.New("already in use")
var errMissing = errors.New("connection unavailable")

func secret() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}
func hash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
func matches(expected, raw string) bool {
	return subtle.ConstantTimeCompare([]byte(expected), []byte(hash(raw))) == 1
}

func (s *Server) create(ctx context.Context, name string) (connection, string, string, error) {
	key, pw := secret(), secret()
	c := connection{ID: name + "." + secret()[:24], Name: name, Expires: time.Now().Add(s.cfg.TTL).Unix(), CLIHash: hash(key), DockerHash: hash(pw)}
	err := s.db.change(ctx, name, func(old connection) (connection, error) {
		if old.live() {
			return old, errTaken
		}
		return c, nil
	})
	return c, key, pw, err
}

func (s *Server) consume(ctx context.Context, name, key string) (connection, error) {
	var result connection
	err := s.db.change(ctx, name, func(c connection) (connection, error) {
		if !c.live() || !matches(c.CLIHash, key) {
			return c, errMissing
		}
		c.CLIHash = ""
		result = c
		return c, nil
	})
	return result, err
}

func (s *Server) revoke(ctx context.Context, name, id string) error {
	return s.db.change(ctx, name, func(c connection) (connection, error) {
		if c.ID != id || id == "" {
			return c, errMissing
		}
		return connection{}, nil
	})
}

func (s *Server) active(ctx context.Context, name string) (*connection, error) {
	if name == "" {
		return nil, nil
	}
	c, err := s.db.get(ctx, name)
	if err != nil || !c.live() {
		return nil, err
	}
	c.Online = s.lookup(c.ID) != nil
	return &c, nil
}

func (s *Server) authorize(ctx context.Context, name, password string) (string, error) {
	if len(password) != 64 || strings.Contains(name, "/") {
		return "", errMissing
	}
	c, err := s.db.get(ctx, name)
	if err != nil {
		return "", err
	}
	if !c.live() || !matches(c.DockerHash, password) {
		return "", errMissing
	}
	return c.ID, nil
}
