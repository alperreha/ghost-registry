// Package protocol contains the small shared surface between relay and CLI.
package protocol

import (
	"context"
	"io"
	"net"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/hashicorp/yamux"
)

var (
	Username = regexp.MustCompile("^[a-z][a-z0-9-]{1,28}[a-z0-9]$")
	Digest   = regexp.MustCompile("^sha256:[0-9a-f]{64}$")
	resource = regexp.MustCompile(`^/v2/([a-z0-9-]+/(?:[a-z0-9]+(?:(?:[._]|__|-+)[a-z0-9]+)*/)*[a-z0-9]+(?:(?:[._]|__|-+)[a-z0-9]+)*)/(manifests|blobs/uploads|blobs)/([a-zA-Z0-9_.:-]*)$`)
	tag      = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`)
	upload   = regexp.MustCompile("^[a-f0-9]{32}$")
)

type Inventory struct {
	Images []string `json:"images"`
	Other  []string `json:"other,omitempty"`
	Push   bool     `json:"push"`
}

func Loopback(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

func ValidOrigin(u *url.URL) bool {
	return u.Hostname() != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && u.Path == "" &&
		(u.Scheme == "https" || (u.Scheme == "http" && Loopback(u.Hostname())))
}

// Parse limits both sides of the tunnel to a single Docker namespace.
// In particular there is no endpoint for arbitrary Docker Engine requests.
func Parse(path, user string) (repo, kind, ref string, ok bool) {
	p := resource.FindStringSubmatch(path)
	if p == nil || len(p[1]) > 255 || !strings.HasPrefix(p[1], user+"/") {
		return
	}
	repo, kind, ref = p[1], p[2], p[3]
	switch kind {
	case "blobs":
		ok = Digest.MatchString(ref)
	case "manifests":
		ok = tag.MatchString(ref) || Digest.MatchString(ref)
	case "blobs/uploads":
		ok = ref == "" || upload.MatchString(ref)
	}
	return
}

func Tunnel(ctx context.Context, ws *websocket.Conn, relay bool) (*yamux.Session, error) {
	cfg := yamux.DefaultConfig()
	cfg.LogOutput = io.Discard
	cfg.MaxStreamWindowSize = 4 << 20
	cfg.KeepAliveInterval = 15 * time.Second
	cfg.StreamOpenTimeout = 15 * time.Second
	c := websocket.NetConn(ctx, ws, websocket.MessageBinary)
	if relay {
		return yamux.Client(c, cfg)
	}
	return yamux.Server(c, cfg)
}
