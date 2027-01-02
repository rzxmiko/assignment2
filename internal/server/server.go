package server

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/rzxmiko/assignment2/internal/model"
	"github.com/rzxmiko/assignment2/internal/store"
)

type Server struct {
	store     *store.Store[string, string]
	requests  atomic.Int64
	startedAt time.Time
}

func New(st *store.Store[string, string]) *Server {
	return &Server{
		store:     st,
		startedAt: time.Now(),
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
	mux.HandleFunc("POST /data", s.handleCreate)
	mux.HandleFunc("GET /stats", s.handleStats)
	mux.HandleFunc("/data", s.handleMethodNotAllowed)
	mux.HandleFunc("/data/{key}", s.handleMethodNotAllowed)
	mux.HandleFunc("/stats", s.handleMethodNotAllowed)
	mux.HandleFunc("/", s.handleNotFound)
	return s.countRequests(mux)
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

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var pair model.Pair
	err := json.NewDecoder(r.Body).Decode(&pair)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid JSON"})
		return
	}
	if pair.Key == "" || pair.Value == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "key and value are required"})
		return
	}
	s.store.Set(pair.Key, pair.Value)
	writeJSON(w, http.StatusCreated, pair)
}

func (s *Server) Stats() model.Stats {
	return model.Stats{
		Requests:      s.requests.Load(),
		Keys:          len(s.store.Snapshot()),
		UptimeSeconds: int64(time.Since(s.startedAt).Seconds()),
	}
}
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Stats())
}

func (s *Server) countRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: "path not found"})
}
func (s *Server) handleMethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusMethodNotAllowed, model.ErrorResponse{Error: "method not allowed"})
}
