package server

import (
	"encoding/json"
	"net/http"

	"github.com/rzxmiko/assignment2/internal/store"
)

type Server struct {
	store *store.Store[string, string]
}

func New(st *store.Store[string, string]) *Server {
	return &Server{
		store: st,
	}
}

func (s *Server) handleGetAll(w http.ResponseWriter, r *http.Request) {
	pairs := s.store.Snapshot()
	writeJSON(w, http.StatusOK, pairs)
}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /data", s.handleGetAll)
	return mux
}
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
