package service

import (
	"fmt"
	"orbitrelay/domain"
	"orbitrelay/event"
	"time"
)

func (s *Service) RegisterSatellite(v domain.Satellite) error {
	if err := s.Registry.AddSatellite(v); err != nil {
		return err
	}
	_, err := s.appendEvent(event.Envelope{AggregateID: v.ID, Type: event.SatelliteRegistered, Payload: v, OccurredAt: v.CreatedAt})
	return err
}
func (s *Service) RegisterStation(v domain.GroundStation) error {
	if err := s.Registry.AddStation(v); err != nil {
		return err
	}
	_, err := s.appendEvent(event.Envelope{AggregateID: v.ID, Type: event.StationRegistered, Payload: v, OccurredAt: v.CreatedAt})
	return err
}
func (s *Service) RegisterWindow(v domain.Window) error {
	if err := s.Registry.AddWindow(v); err != nil {
		return err
	}
	_, err := s.appendEvent(event.Envelope{AggregateID: v.ID, Type: event.WindowRegistered, Payload: v, OccurredAt: v.CreatedAt})
	return err
}
func (s *Service) SubmitRequest(v domain.ObservationRequest) error {
	if v.IdempotencyKey == "" {
		return fmt.Errorf("idempotency key required")
	}
	if err := s.Registry.AddRequest(v); err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err := s.appendEvent(event.Envelope{AggregateID: v.ID, Type: event.RequestCreated, Payload: v, OccurredAt: now})
	return err
}
func (s *Service) PlanRequest(requestID, planID string) error {
	_, _, _, rs := s.Registry.Snapshot()
	r, ok := rs[requestID]
	if !ok {
		return fmt.Errorf("request not found")
	}
	if err := s.CreatePlan(planID, requestID); err != nil {
		return err
	}
	_ = r
	return s.Plan(planID)
}
func (s *Service) FailPlan(id, reason string) error {
	p := s.Plans[id]
	if p == nil {
		return fmt.Errorf("plan not found")
	}
	if p.Status == domain.StatusFailed {
		return nil
	}
	p.Status = domain.StatusFailed
	p.FailureReason = reason
	now := time.Now().UTC()
	return s.Store.Append(event.Record{Time: now, AggregateID: id, Type: event.PlanFailed, Payload: map[string]any{"reason": reason}})
}
func (s *Service) StartStep(id string, index int, owner string) error {
	p := s.Plans[id]
	if p == nil || index < 0 || index >= len(p.Steps) {
		return fmt.Errorf("step not found")
	}
	if index > 0 && p.Steps[index-1].Status != domain.StepCompleted {
		return fmt.Errorf("previous step incomplete")
	}
	if p.Steps[index].Status == domain.StepRunning {
		return nil
	}
	now := time.Now().UTC()
	p.Steps[index].Status = domain.StepRunning
	p.Steps[index].Owner = owner
	p.Steps[index].StartedAt = &now
	return s.Store.Append(event.Record{Time: now, AggregateID: id, Type: event.StepStarted, Payload: map[string]any{"index": index, "owner": owner}})
}
