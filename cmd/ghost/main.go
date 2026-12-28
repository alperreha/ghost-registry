package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/alperreha/ghost-registry/internal/local"
	"github.com/alperreha/ghost-registry/internal/protocol"
	"github.com/coder/websocket"
	"golang.org/x/term"
)

var version = "dev"

const usage = "Usage: ghost connect --user USER [--server URL] [--list-all] [--allow-push]"

func main() {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "--version", "version", "-v":
			fmt.Println("ghost", version)
			return
		case "--help", "-h", "help":
			fmt.Println(usage)
			fmt.Println("Run ghost connect --help for options. Paste the one-time key at the prompt.")
			return
		}
	}
	if len(os.Args) < 2 || os.Args[1] != "connect" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	fs := flag.NewFlagSet("connect", flag.ExitOnError)
	server := fs.String("server", "https://ghost-registry.yazgan.xyz", "Registry origin")
	user := fs.String("user", "", "Registry username")
	listAll := fs.Bool("list-all", false, "Also list unshared local tags in your dashboard")
	push := fs.Bool("allow-push", false, "Accept pushes into the temporary registry")
	fs.Parse(os.Args[2:])
	if fs.NArg() != 0 {
		return errors.New("unexpected arguments. Paste the CLI key at the prompt")
	}
	u, err := url.Parse(strings.TrimRight(*server, "/"))
	if err != nil || !protocol.ValidOrigin(u) {
		return errors.New("use an HTTPS server origin, or HTTP on loopback")
	}
	if !protocol.Username.MatchString(*user) {
		return errors.New("provide a valid --user")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dir, err := os.MkdirTemp("", "ghost-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	key := os.Getenv("GHOST_KEY")
	os.Unsetenv("GHOST_KEY")
	registry := local.New(dir, u.Host, *user)
	registry.ListAll, registry.Push = *listAll, *push
	if _, err = registry.Inventory(ctx); err != nil {
		return fmt.Errorf("check Docker CLI and engine: %w", err)
	}
	fmt.Printf("Sharing %s/%s/* only. Push: %t. List other tags: %t.\n", u.Host, *user, *push, *listAll)
	if key == "" {
		fmt.Fprint(os.Stderr, "One-time CLI key: ")
		if term.IsTerminal(int(os.Stdin.Fd())) {
			var data []byte
			data, err = term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Fprintln(os.Stderr)
			key = string(data)
		} else {
			key, err = bufio.NewReader(io.LimitReader(os.Stdin, 67)).ReadString('\n')
		}
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return errors.New("could not read CLI key")
	}
	key = strings.TrimSpace(key)
	if len(key) != 64 {
		return errors.New("invalid key")
	}
	u.Scheme = strings.Replace(u.Scheme, "http", "ws", 1)
	u.Path = "/api/tunnel"
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	dial, cancel := context.WithTimeout(ctx, 15*time.Second)
	ws, resp, err := websocket.Dial(dial, u.String(), &websocket.DialOptions{
		HTTPClient: client, HTTPHeader: http.Header{"Authorization": {"Bearer " + key}, "X-Ghost-User": {*user}},
	})
	cancel()
	if err != nil {
		if resp != nil && resp.StatusCode == 401 {
			return errors.New("wrong username or expired/used key")
		}
		return err
	}
	defer ws.CloseNow()
	session, err := protocol.Tunnel(ctx, ws, false)
	if err != nil {
		return err
	}
	defer session.Close()
	srv := &http.Server{Handler: registry, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, BaseContext: func(net.Listener) context.Context { return ctx }}
	fmt.Println("Connected. Keep this terminal open. Ctrl+C disconnects and revokes access.")
	err = srv.Serve(session)
	stop()
	shutdown, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	if e := srv.Shutdown(shutdown); e != nil {
		srv.Close()
	}
	if !session.IsClosed() && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	fmt.Println("Disconnected. Create a new connection to share again.")
	return nil
}
