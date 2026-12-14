// Package gateway owns the HTTP boundary of the White Cell control plane.
package gateway

import (
	"io/fs"
	"net/http"
)

// New allows API-only development before the dashboard has been built.
func New(dashboard fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(`{"service":"white-cell","status":"ok"}`))
	})
	if dashboard != nil {
		mux.Handle("GET /", http.FileServerFS(dashboard))
	}
	return mux
}
