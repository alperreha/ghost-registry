// Package local serves a temporary registry on a yamux listener, never a TCP port.
package local

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alperreha/ghost-registry/internal/protocol"
	"github.com/google/go-containerregistry/pkg/v1/tarball"
)

type Registry struct {
	Dir, Host, User string
	ListAll, Push   bool

	mu      sync.Mutex
	tags    map[string]string
	uploads map[string]string
}

func New(dir, host, user string) *Registry {
	return &Registry{Dir: dir, Host: host, User: user, tags: map[string]string{}, uploads: map[string]string{}}
}

func docker(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stderr = os.Stderr
	b, err := cmd.Output()
	return strings.TrimSpace(string(b)), err
}

func (g *Registry) Inventory(ctx context.Context) (protocol.Inventory, error) {
	result := protocol.Inventory{Images: []string{}, Push: g.Push}
	list, err := docker(ctx, "image", "ls", "--format", "{{.Repository}}:{{.Tag}}")
	if err != nil {
		return result, err
	}
	for item := range strings.SplitSeq(list, "\n") {
		if item == "" || strings.Contains(item, "<none>") {
			continue
		}
		if strings.HasPrefix(item, g.Host+"/"+g.User+"/") {
			result.Images = append(result.Images, item)
		} else if g.ListAll {
			result.Other = append(result.Other, item)
		}
	}
	g.mu.Lock()
	for ref, id := range g.tags {
		if id == "push" {
			result.Images = append(result.Images, g.Host+"/"+ref)
		}
	}
	g.mu.Unlock()
	slices.Sort(result.Images)
	result.Images = slices.Compact(result.Images)
	return result, nil
}

func (g *Registry) file(kind, ref string) string {
	return filepath.Join(g.Dir, fmt.Sprintf("%s-%x", kind, sha256.Sum256([]byte(ref))))
}

func (g *Registry) save(kind, ref string, data io.Reader) error {
	path := g.file(kind, ref)
	if _, err := os.Stat(path); err == nil && kind == "blob" {
		return nil
	}
	f, err := os.CreateTemp(g.Dir, "writing-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = io.Copy(f, data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

// Export on the first request for a tag. Re-check its image ID on every
// subsequent resolution, including after untagging or rebuilding.
func (g *Registry) export(ctx context.Context, repo, tag string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	ref := repo + ":" + tag
	if g.tags[ref] == "push" {
		return nil
	}
	full := g.Host + "/" + ref
	id, err := docker(ctx, "image", "inspect", "--format", "{{.Id}}", full)
	if err != nil {
		return err
	}
	if g.tags[ref] == id {
		return nil
	}
	tar := filepath.Join(g.Dir, "export.tar")
	defer os.Remove(tar)
	if _, err = docker(ctx, "image", "save", "-o", tar, full); err != nil {
		return err
	}
	img, err := tarball.ImageFromPath(tar, nil)
	if err != nil {
		return err
	}
	raw, err := img.RawConfigFile()
	if err != nil {
		return err
	}
	if err = g.save("blob", digest(raw), bytes.NewReader(raw)); err != nil {
		return err
	}
	layers, err := img.Layers()
	if err != nil {
		return err
	}
	for _, layer := range layers {
		if err = ctx.Err(); err != nil {
			return err
		}
		h, err := layer.Digest()
		if err != nil {
			return err
		}
		data, err := layer.Compressed()
		if err != nil {
			return err
		}
		err = g.save("blob", h.String(), data)
		data.Close()
		if err != nil {
			return err
		}
	}
	manifest, err := img.RawManifest()
	if err != nil {
		return err
	}
	if err = g.manifest(repo, tag, manifest); err != nil {
		return err
	}
	g.tags[ref] = id
	return nil
}

func digest(data []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(data)) }

func (g *Registry) manifest(repo, tag string, data []byte) error {
	d := digest(data)
	if err := g.save("manifest", repo+"@"+d, bytes.NewReader(data)); err != nil {
		return err
	}
	if protocol.Digest.MatchString(tag) {
		return nil
	}
	return g.save("manifest", repo+"@"+tag, bytes.NewReader(data))
}

func (g *Registry) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" && r.URL.Path == "/images" {
		inv, err := g.Inventory(r.Context())
		if err != nil {
			http.Error(w, "Docker unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(inv)
		return
	}
	repo, kind, ref, ok := protocol.Parse(r.URL.Path, g.User)
	if !ok {
		http.Error(w, "Denied", 403)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		if !g.Push {
			http.Error(w, "Start the CLI with --allow-push to receive uploads", 403)
			return
		}
		g.write(w, r, repo, kind, ref)
		return
	}
	switch kind {
	case "manifests":
		if !protocol.Digest.MatchString(ref) {
			if err := g.export(r.Context(), repo, ref); err != nil {
				log.Printf("Cannot export %s:%s: %v", repo, ref, err)
				http.NotFound(w, r)
				return
			}
		}
		data, err := os.ReadFile(g.file("manifest", repo+"@"+ref))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		var meta struct {
			MediaType string `json:"mediaType"`
		}
		json.Unmarshal(data, &meta)
		if meta.MediaType == "" {
			meta.MediaType = "application/vnd.docker.distribution.manifest.v2+json"
		}
		w.Header().Set("Content-Type", meta.MediaType)
		w.Header().Set("Docker-Content-Digest", digest(data))
		w.Header().Set("Content-Length", fmt.Sprint(len(data)))
		w.Write(data)
	case "blobs":
		f, err := os.Open(g.file("blob", ref))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Docker-Content-Digest", ref)
		http.ServeContent(w, r, "", time.Time{}, f)
	default:
		http.NotFound(w, r)
	}
}
