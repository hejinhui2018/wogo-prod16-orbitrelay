package service

import (
	"fmt"
	"orbitrelay/domain"
	"orbitrelay/event"
	"orbitrelay/planner"
	"sort"
)

// AllocationDecision is returned to schedulers with the selected resources.
type AllocationDecision struct {
	planner.Allocation
	Window domain.Window `json:"window"`
	PlanID string        `json:"plan_id"`
}

// AllocateRequest chooses a compatible pass and binds it to a plan.
func (s *Service) AllocateRequest(requestID, planID string) (AllocationDecision, error) {
	_, stations, windows, requests := s.Registry.Snapshot()
	request, ok := requests[requestID]
	if !ok {
		return AllocationDecision{}, fmt.Errorf("request %s not found", requestID)
	}
	candidates := make([]domain.Window, 0, len(windows))
	for _, window := range windows {
		candidates = append(candidates, window)
	}
	decision, err := planner.Choose(request, candidates, stations)
	if err != nil {
		return AllocationDecision{}, err
	}
	window := windows[decision.WindowID]
	if planID != "" {
		if err := s.CreatePlan(planID, requestID); err != nil {
			return AllocationDecision{}, err
		}
		if err := s.Plan(planID); err != nil {
			return AllocationDecision{}, err
		}
		_, err = s.appendEvent(event.Envelope{AggregateID: planID, Type: event.PlanNoteAdded, Payload: map[string]string{"note": "window=" + decision.WindowID, "request_id": requestID}, OccurredAt: s.now()})
		if err != nil {
			return AllocationDecision{}, err
		}
	}
	return AllocationDecision{Allocation: decision, Window: window, PlanID: planID}, nil
}

// CandidateWindows exposes ranked decisions for operator explanation.
func (s *Service) CandidateWindows(requestID string) ([]planner.Candidate, error) {
	_, stations, windows, requests := s.Registry.Snapshot()
	request, ok := requests[requestID]
	if !ok {
		return nil, fmt.Errorf("request %s not found", requestID)
	}
	list := make([]domain.Window, 0, len(windows))
	for _, window := range windows {
		list = append(list, window)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Start.Before(list[j].Start) })
	return planner.RankCandidates(request, list, stations), nil
}

// RegisterResources atomically validates a resource bundle before exposing it.
func (s *Service) RegisterResources(satellite domain.Satellite, station domain.GroundStation, window domain.Window) error {
	if err := s.RegisterSatellite(satellite); err != nil {
		return err
	}
	if err := s.RegisterStation(station); err != nil {
		return err
	}
	if err := s.RegisterWindow(window); err != nil {
		return err
	}
	return nil
}
