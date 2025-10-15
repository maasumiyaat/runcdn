package main

import (
	"compress/gzip"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/rs/cors"
)

// GzipResponseWriter wraps http.ResponseWriter to provide gzip compression
type GzipResponseWriter struct {
	http.ResponseWriter
	Writer *gzip.Writer
}

func (gzw GzipResponseWriter) Write(b []byte) (int, error) {
	return gzw.Writer.Write(b)
}

// gzipMiddleware automatically compresses responses if the client supports it.
func gzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Content-Encoding", "gzip")
		gzw := GzipResponseWriter{
			ResponseWriter: w,
			Writer:         gzip.NewWriter(w),
		}
		defer gzw.Writer.Close()
		next.ServeHTTP(gzw, r)
	})
}

// loggingMiddleware logs each HTTP request with timing info.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	addr := ":8181"
	staticDir := "./static"

	// Ensure the directory exists
	if _, err := os.Stat(staticDir); os.IsNotExist(err) {
		log.Fatalf("Static directory %s not found", staticDir)
	}

	// Serve static files
	fileServer := http.FileServer(http.Dir(staticDir))
	staticHandler := http.StripPrefix("/", fileServer)

	// Wrap with middlewares
	handler := loggingMiddleware(
		gzipMiddleware(
			cors.AllowAll().Handler(staticHandler),
		),
	)

	server := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Printf("🚀 MiniCDN running at http://%s/", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
