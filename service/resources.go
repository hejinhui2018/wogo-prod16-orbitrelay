package service

import (
	"fmt"
	"orbitrelay/domain"
	"orbitrelay/planner"
	"sync"
)

// Registry stores validated scheduling resources.
type Registry struct {
	mu         sync.RWMutex
	Satellites map[string]domain.Satellite
	Stations   map[string]domain.GroundStation
	Windows    map[string]domain.Window
	Requests   map[string]domain.ObservationRequest
}

// NewRegistry creates an empty resource registry.
func NewRegistry() *Registry {
	return &Registry{Satellites: map[string]domain.Satellite{}, Stations: map[string]domain.GroundStation{}, Windows: map[string]domain.Window{}, Requests: map[string]domain.ObservationRequest{}}
}

// AddWindow validates references and overlap.
func (r *Registry) AddWindow(w domain.Window) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.Satellites[w.SatelliteID]; !ok {
		return fmt.Errorf("satellite not found")
	}
	if _, ok := r.Stations[w.StationID]; !ok {
		return fmt.Errorf("station not found")
	}
	if !w.Start.Before(w.End) {
		return fmt.Errorf("invalid interval")
	}
	if err := w.Validate(); err != nil {
		return err
	}
	if err := planner.Conflict(w, func() []domain.ObservationRequest {
		x := []domain.ObservationRequest{}
		for _, v := range r.Requests {
			x = append(x, v)
		}
		return x
	}(), r.Windows); err != nil {
		return err
	}
	r.Windows[w.ID] = w
	return nil
}

func (r *Registry) AddSatellite(v domain.Satellite) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if v.ID == "" {
		return fmt.Errorf("satellite id required")
	}
	r.Satellites[v.ID] = v
	return nil
}
func (r *Registry) AddStation(v domain.GroundStation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if v.ID == "" {
		return fmt.Errorf("station id required")
	}
	r.Stations[v.ID] = v
	return nil
}
func (r *Registry) AddRequest(v domain.ObservationRequest) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := v.Validate(); err != nil {
		return err
	}
	if _, ok := r.Satellites[v.SatelliteID]; !ok {
		return fmt.Errorf("satellite not found")
	}
	if _, ok := r.Stations[v.StationID]; !ok {
		return fmt.Errorf("station not found")
	}
	if _, ok := r.Windows[v.WindowID]; !ok {
		return fmt.Errorf("window not found")
	}
	if old, ok := r.Requests[v.ID]; ok && old.IdempotencyKey == v.IdempotencyKey {
		return nil
	}
	if err := planner.Conflict(r.Windows[v.WindowID], []domain.ObservationRequest{}, r.Windows); err != nil {
		return err
	}
	r.Requests[v.ID] = v
	return nil
}
func (r *Registry) Snapshot() (map[string]domain.Satellite, map[string]domain.GroundStation, map[string]domain.Window, map[string]domain.ObservationRequest) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.Satellites, r.Stations, r.Windows, r.Requests
}
