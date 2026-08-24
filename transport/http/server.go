package http

import (
	"encoding/json"
	"net/http"
	"orbitrelay/audit"
	"orbitrelay/service"
	"orbitrelay/store"
	"strconv"
	"strings"
)

// Server exposes the business service through HTTP.
type Server struct {
	Svc   *service.Service
	Store *store.JSONLStore
}

// Handler returns API routes.
func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/health", s.health)
	m.HandleFunc("/metrics", s.metrics)
	m.HandleFunc("/integrity", s.integrity)
	m.HandleFunc("/reconcile", s.reconcile)
	m.HandleFunc("/telemetry/", s.telemetry)
	m.HandleFunc("/commands/", s.commands)
	m.HandleFunc("/plans/", s.plan)
	m.HandleFunc("/events", s.events)
	return m
}
func (s *Server) plan(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/plans/")
	if r.Method == "POST" {
		if err := s.Svc.CreatePlan(id, r.URL.Query().Get("request_id")); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"id": id})
		return
	}
	if p := s.Svc.Plans[id]; p != nil {
		json.NewEncoder(w).Encode(p)
		return
	}
	http.NotFound(w, r)
}
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	rs, err := s.Store.Read()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	a, _ := strconv.ParseUint(r.URL.Query().Get("after"), 10, 64)
	json.NewEncoder(w).Encode(audit.Filter(rs, r.URL.Query().Get("aggregate"), a))
}
