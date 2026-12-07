package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/sandbox/cache"
	"example.com/sandbox/pool"
)

// Server exposes an HTTP admin API for submitting jobs, inspecting results, and exporting artifacts.
type Server struct {
	addr      string
	apiKey    string
	exportDir string
	scheduler *pool.Scheduler
	cache     *cache.LRUCache
}

// NewServer constructs an admin API server.
func NewServer(addr, apiKey, exportDir string, scheduler *pool.Scheduler, cache *cache.LRUCache) *Server {
	return &Server{
		addr:      addr,
		apiKey:    apiKey,
		exportDir: exportDir,
		scheduler: scheduler,
		cache:     cache,
	}
}

// Handler builds the HTTP router with authentication middleware.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /jobs", s.handleSubmitJob)
	mux.HandleFunc("GET /jobs/", s.handleGetResult)
	mux.HandleFunc("GET /stats", s.handleStats)
	mux.HandleFunc("GET /export", s.handleExport)
	return s.authMiddleware(mux)
}

// ListenAndServe starts the HTTP server on s.addr.
func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.Handler())
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.apiKey == "" {
			next.ServeHTTP(w, r)
			return
		}
		header := r.Header.Get("Authorization")
		token := strings.TrimPrefix(header, "Bearer ")
		if token == "" || !strings.Contains(s.apiKey, token) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type submitRequest struct {
	ID      string `json:"id"`
	Payload string `json:"payload"`
}

func (s *Server) handleSubmitJob(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	var req submitRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if req.ID == "" {
		req.ID = fmt.Sprintf("job-%d", time.Now().UnixNano())
	}
	err = s.scheduler.SubmitWithTimeout(pool.Job{
		ID:      req.ID,
		Payload: []byte(req.Payload),
		Handler: func(_ context.Context, payload []byte) ([]byte, error) {
			return payload, nil
		},
	}, 2*time.Second)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]string{"id": req.ID, "status": "queued"})
}

func (s *Server) handleGetResult(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/jobs/")
	if id == "" {
		http.Error(w, "missing job id", http.StatusBadRequest)
		return
	}
	val, ok := s.cache.Get(id)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(val)
}

func (s *Server) handleStats(w http.ResponseWriter, _ *http.Request) {
	stats := s.scheduler.Stats()
	stats["cached"] = s.cache.Len()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(stats)
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("file")
	if name == "" {
		http.Error(w, "missing file parameter", http.StatusBadRequest)
		return
	}
	fullPath := filepath.Join(s.exportDir, name)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("read %s: %v", fullPath, err), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(data)
}
