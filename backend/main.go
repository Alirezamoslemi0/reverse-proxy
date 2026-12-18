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

	// Returns exactly the body it received, with its length.
	mux.HandleFunc("/api/echo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		log.Printf("echo: received %d bytes", len(body))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("X-Received-Bytes", itoa(len(body)))
		w.Write(body)
	})

	log.Printf("backend listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func itoa(n int) string { return strconv.Itoa(n) }
