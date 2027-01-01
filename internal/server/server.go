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
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(pairs)
}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /data", s.handleGetAll)
	return mux
}
