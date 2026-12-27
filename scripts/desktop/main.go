// Docker Desktop's daemon sees its own VM on loopback. Publish just the test
// registry and WebSocket into that VM. Never expose the demo account API.
package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

func main() {
	dst, err := url.Parse("http://host.docker.internal:" + os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(dst)
	http.Handle("/v2/", proxy)
	http.Handle("/api/tunnel", proxy)
	srv := http.Server{Addr: ":18081", ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
