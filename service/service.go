package service

import (
	"fmt"
	"orbitrelay/clock"
	"orbitrelay/domain"
	"orbitrelay/event"
	"orbitrelay/planner"
	"orbitrelay/recovery"
	"orbitrelay/store"
	"orbitrelay/workflow"
	"sync"
	"time"
)

// Service coordinates domain operations and event persistence.
type Service struct {
	Store      *store.JSONLStore
	Plans      map[string]*domain.Plan
	Registry   *Registry
	Executions map[string]*Execution
	Commands   map[string]*domain.CommandBatch
	Telemetry  map[string][]domain.TelemetryFrame
	Index      *recovery.Index
	Metrics    *Metrics
	Clock      clock.Clock
	mu         sync.RWMutex
}

// New creates a service and replays persisted events.
func New(st *store.JSONLStore, records []event.Record) *Service {
	index := recovery.BuildIndex(records)
	commands := map[string]*domain.CommandBatch{}
	for id, command := range index.Commands {
		copy := command
		commands[id] = &copy
	}
	metrics := &Metrics{}
	for _, record := range records {
		metrics.Observe(record)
	}
	registry := NewRegistry()
	executions := map[string]*Execution{}
	for id, persisted := range index.Executions {
		copy := Execution{ID: persisted.ID, PlanID: persisted.PlanID, Step: persisted.Step, Status: ExecutionStatus(persisted.Status), Attempts: persisted.Attempts, Failure: persisted.Failure, QueuedAt: persisted.QueuedAt, UpdatedAt: persisted.UpdatedAt}
		if copy.ID == "" {
			copy.ID = id
		}
		executions[id] = &copy
	}
	for _, satellite := range index.Satellites {
		registry.Satellites[satellite.ID] = satellite
	}
	for _, station := range index.Stations {
		registry.Stations[station.ID] = station
	}
	for _, window := range index.Windows {
		registry.Windows[window.ID] = window
	}
	for _, request := range index.Requests {
		registry.Requests[request.ID] = request
	}
	return &Service{Store: st, Plans: recovery.Replay(records), Registry: registry, Executions: executions, Commands: commands, Telemetry: index.Telemetry, Index: index, Metrics: metrics, Clock: clock.Real{}}
}
func (s *Service) apply(r event.Record) {
	if r.Type == event.PlanCreated {
		p := domain.Plan{ID: r.AggregateID, Status: domain.StatusDraft, CreatedAt: r.Time, UpdatedAt: r.Time}
		s.Plans[p.ID] = &p
	}
}

// CreatePlan records a draft plan.
func (s *Service) CreatePlan(id, requestID string) error {
	if id == "" {
		return fmt.Errorf("plan id required")
	}
	if s.Plans[id] != nil {
		return nil
	}
	now := time.Now().UTC()
	if err := s.Store.Append(event.Record{Time: now, AggregateID: id, Type: event.PlanCreated, Payload: map[string]string{"request_id": requestID}}); err != nil {
		return err
	}
	s.apply(event.Record{Time: now, AggregateID: id, Type: event.PlanCreated, Payload: map[string]string{"request_id": requestID}})
	return nil
}

// Plan moves a draft into planned and allocates standard steps.
func (s *Service) Plan(id string) error {
	p := s.Plans[id]
	if p == nil {
		return fmt.Errorf("plan %s not found", id)
	}
	if p.Status != domain.StatusDraft {
		return nil
	}
	p.Steps = planner.BuildSteps()
	return s.transition(id, domain.StatusPlanned)
}

// AdvanceStep completes an ordered step and is idempotent for repeats.
func (s *Service) AdvanceStep(id string, index int, summary string) error {
	p := s.Plans[id]
	if p == nil {
		return fmt.Errorf("plan %s not found", id)
	}
	if index < 0 || index >= len(p.Steps) {
		return fmt.Errorf("step index out of range")
	}
	if p.Steps[index].Status == domain.StepCompleted {
		return nil
	}
	if index > 0 && p.Steps[index-1].Status != domain.StepCompleted {
		return fmt.Errorf("previous step incomplete")
	}
	now := time.Now().UTC()
	p.Steps[index].Status = domain.StepCompleted
	p.Steps[index].Summary = summary
	p.Steps[index].EndedAt = &now
	return s.Store.Append(event.Record{Time: now, AggregateID: id, Type: event.StepAdvanced, Payload: map[string]any{"index": index, "status": domain.StepCompleted, "summary": summary}})
}
func (s *Service) transition(id string, status domain.PlanStatus) error {
	if err := workflow.CanTransition(s.Plans[id].Status, status); err != nil {
		return err
	}
	now := time.Now().UTC()
	p := s.Plans[id]
	p.Status = status
	p.UpdatedAt = now
	return s.Store.Append(event.Record{Time: now, AggregateID: id, Type: event.PlanStatusChanged, Payload: map[string]any{"status": status, "steps": p.Steps, "request_id": p.RequestID}})
}
