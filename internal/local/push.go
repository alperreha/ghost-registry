package local

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/alperreha/ghost-registry/internal/protocol"
)

// Uploaded images stay in the private temporary registry. Never load or
// execute a remote image in the user's Docker Engine.
func (g *Registry) write(w http.ResponseWriter, r *http.Request, repo, kind, ref string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	h := w.Header()
	if kind == "manifests" && r.Method == "PUT" {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
		var meta struct {
			SchemaVersion int
			MediaType     string
		}
		if err != nil || json.Unmarshal(data, &meta) != nil || meta.SchemaVersion != 2 ||
			(protocol.Digest.MatchString(ref) && digest(data) != ref) || strings.ContainsAny(meta.MediaType, "\r\n") {
			http.Error(w, "Invalid manifest", 400)
			return
		}
		if err = g.manifest(repo, ref, data); err != nil {
			http.Error(w, "Cannot store manifest", 500)
			return
		}
		if !protocol.Digest.MatchString(ref) {
			g.tags[repo+":"+ref] = "push"
		}
		h.Set("Docker-Content-Digest", digest(data))
		h.Set("Location", r.URL.Path)
		w.WriteHeader(201)
		return
	}
	if kind != "blobs/uploads" {
		http.Error(w, "Unsupported", 405)
		return
	}
	if ref == "" && r.Method == "POST" {
		if len(g.uploads) >= 64 {
			http.Error(w, "Too many uploads", 429)
			return
		}
		var id [16]byte
		rand.Read(id[:])
		ref = fmt.Sprintf("%x", id)
		g.uploads[ref] = repo
	} else if (r.Method != "PATCH" && r.Method != "PUT") || g.uploads[ref] != repo {
		http.NotFound(w, r)
		return
	}
	path := g.file("upload", ref)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)
	if err != nil {
		http.Error(w, "Cannot open upload", 500)
		return
	}
	defer f.Close()
	offset, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		http.Error(w, "Cannot seek", 500)
		return
	}
	if span := r.Header.Get("Content-Range"); span != "" && !strings.HasPrefix(span, fmt.Sprint(offset)+"-") {
		http.Error(w, "Invalid offset", 416)
		return
	}
	const maxLayer = 4 << 30
	n, err := io.Copy(f, http.MaxBytesReader(w, r.Body, maxLayer-offset))
	if err != nil {
		delete(g.uploads, ref)
		os.Remove(path)
		http.Error(w, "Failed upload or layer above 4 GiB", 413)
		return
	}
	h.Set("Docker-Upload-UUID", ref)
	d := r.URL.Query().Get("digest")
	if r.Method == "PUT" || (r.Method == "POST" && d != "") {
		delete(g.uploads, ref)
		defer os.Remove(path)
		hash := sha256.New()
		if _, err = f.Seek(0, io.SeekStart); err == nil {
			_, err = io.Copy(hash, f)
		}
		if err != nil || d != fmt.Sprintf("sha256:%x", hash.Sum(nil)) {
			http.Error(w, "Invalid digest", 400)
			return
		}
		if err = os.Rename(path, g.file("blob", d)); err != nil {
			http.Error(w, "Cannot store blob", 500)
			return
		}
		h.Set("Docker-Content-Digest", d)
		h.Set("Location", "/v2/"+repo+"/blobs/"+d)
		w.WriteHeader(201)
		return
	}
	h.Set("Location", "/v2/"+repo+"/blobs/uploads/"+ref)
	h.Set("Range", fmt.Sprintf("0-%d", max(0, offset+n-1)))
	w.WriteHeader(202)
}
