package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var quotes = []string{
	"Talk is cheap. Show me the code. - Linus Torvalds",
	"Simplicity is the ultimate sophistication. - Leonardo da Vinci",
	"Programs must be written for people to read. - Harold Abelson",
	"Premature optimization is the root of all evil. - Donald Knuth",
	"Make it work, make it right, make it fast. - Kent Beck",
}

var requestCount uint64

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", index)
	mux.HandleFunc("/healthz", health)
	mux.HandleFunc("/time", currentTime)
	mux.HandleFunc("/quote", quote)
	mux.HandleFunc("/echo", echo)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           logRequests(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on http://localhost:%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html>
<html>
<head>
  <meta charset="utf-8">
  <title>Hello from Go</title>
  <style>
    body { font-family: system-ui, sans-serif; max-width: 40rem; margin: 3rem auto; padding: 0 1rem; }
    code { background: #eee; padding: .1rem .3rem; border-radius: 4px; }
  </style>
</head>
<body>
  <h1>Hello from Go</h1>
  <p>This server has handled <strong>%d</strong> requests.</p>
  <ul>
    <li><a href="/time">/time</a> - current server time (JSON)</li>
    <li><a href="/quote">/quote</a> - a random programming quote</li>
    <li><a href="/echo?name=Go">/echo?name=Go</a> - greets you back</li>
    <li><a href="/healthz">/healthz</a> - health check</li>
  </ul>
</body>
</html>`, atomic.LoadUint64(&requestCount))
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "ok")
}

func currentTime(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"time": now.Format(time.RFC3339),
		"unix": now.Unix(),
	})
}

func quote(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"quote": quotes[rand.Intn(len(quotes))],
	})
}

func echo(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "world"
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "hello, " + name,
	})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		atomic.AddUint64(&requestCount, 1)
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}
