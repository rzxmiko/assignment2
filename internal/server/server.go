package server

import (
	"encoding/json"
	"net/http"

	"github.com/rzxmiko/assignment2/internal/model"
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
	mux.HandleFunc("GET /data/{key}", s.handleGetOne)
	mux.HandleFunc("DELETE /data/{key}", s.handleDelete)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func (s *Server) handleGetOne(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	value, ok := s.store.Get(key)
	if !ok {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: "key " + key + " not found"})
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: key, Value: value})
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	ok := s.store.Delete(key)
	if !ok {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: "key " + key + " not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": key})
}
