package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}
	hostname, _ := os.Hostname()

	mux := http.NewServeMux()

	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"service":  "website-backend",
			"hostname": hostname,
			"message":  "Hello from the shared backend",
		})
	})

	// The frontend expects the original POST body byte for byte.
	mux.HandleFunc("/api/echo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Printf("echo: read request body: %v", err)
			http.Error(w, "could not read request body", http.StatusBadRequest)
			return
		}
		log.Printf("echo: received %d bytes", len(body))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("X-Received-Bytes", strconv.Itoa(len(body)))
		if _, err := w.Write(body); err != nil {
			log.Printf("echo: write response: %v", err)
		}
	})

	log.Printf("backend listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
