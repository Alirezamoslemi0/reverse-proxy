package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := env("PORT", "3000")
	name := env("NAME", "Frontend 1")
	color := env("COLOR", "#4f8ef7")
	prefix := strings.TrimRight(env("PREFIX", "/website"), "/")
	backend := env("BACKEND_URL", "") // empty = no backend (e.g. meow server)
	hostname, _ := os.Hostname()

	mux := http.NewServeMux()

	// Main page: different name + color per instance, so you can tell them apart.
	page := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Served-By", name)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>%s</title></head>
<body style="font-family:sans-serif;background:%s;color:white;text-align:center;padding-top:80px">
<h1>%s</h1>
<p>Container: %s</p>
<p>Path requested: %s</p>
</body></html>
`, name, color, name, hostname, r.URL.Path)
	}
	mux.HandleFunc(prefix, page)
	mux.HandleFunc(prefix+"/", page)

	// Test 4 (request direction): show the headers that actually reached the frontend.
	mux.HandleFunc(prefix+"/headers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "Served by: %s\nMethod: %s\nHost: %s\nRemoteAddr: %s\n\nHeaders:\n",
			name, r.Method, r.Host, r.RemoteAddr)
		for k, v := range r.Header {
			fmt.Fprintf(w, "%s: %s\n", k, strings.Join(v, ", "))
		}
	})

	// Test 4 (response direction): frontend sends Connection: Test-X and Test-X.
	// The proxy must remove both before the client sees them.
	mux.HandleFunc(prefix+"/response-headers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Connection", "Test-X")
		w.Header().Set("Test-X", "response")
		w.Header().Set("X-Served-By", name)
		fmt.Fprintln(w, "Check my response headers with: curl -i")
	})

	// Test 3: POST body goes to the shared backend, and the reply comes back.
	mux.HandleFunc(prefix+"/api/echo", func(w http.ResponseWriter, r *http.Request) {
		if backend == "" {
			http.Error(w, "no backend configured", http.StatusNotImplemented)
			return
		}
		resp, err := http.Post(backend+"/api/echo", r.Header.Get("Content-Type"), r.Body)
		if err != nil {
			http.Error(w, "backend error: "+err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("X-Served-By", name)
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
		fmt.Fprintln(w, "Hello! The frontend successfully communicated with the backend.")
	})

	log.Printf("%s listening on :%s with prefix %s", name, port, prefix)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
