package server

import (
	"context"
	"log"
	"net/http"
	"time"
)

// healthz reports that the app is running.
func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	w.Write([]byte("ok"))
}

// readyz reports that the app can serve requests: its database, if it has one,
// is reachable. The error is logged and not shown, because anyone can call it.
func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		log.Println("server: readyz: database:", err)
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok"))
}
