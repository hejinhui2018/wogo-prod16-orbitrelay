package service

import (
	"fmt"
	"orbitrelay/domain"
	"orbitrelay/event"
	"time"
)

type ExecutionStatus string

const (
	ExecQueued    ExecutionStatus = "queued"
	ExecConfirmed ExecutionStatus = "confirmed"
	ExecTimedOut  ExecutionStatus = "timed_out"
	ExecCancelled ExecutionStatus = "cancelled"
)

type Execution struct {
	ID, PlanID          string
	Step                int
	Status              ExecutionStatus
	Attempts            int
	Failure             string
	QueuedAt, UpdatedAt time.Time
}

func (s *Service) QueueExecution(planID string, step int) (*Execution, error) {
	p := s.Plans[planID]
	if p == nil {
		return nil, fmt.Errorf("plan not found")
	}
	if step < 0 || step >= len(p.Steps) {
		return nil, fmt.Errorf("step out of range")
	}
	id := fmt.Sprintf("%s:%d", planID, step)
	if e := s.Executions[id]; e != nil {
		return e, nil
	}
	now := time.Now().UTC()
	e := &Execution{ID: id, PlanID: planID, Step: step, Status: ExecQueued, Attempts: 1, QueuedAt: now, UpdatedAt: now}
	record := event.Record{Time: now, AggregateID: planID, Type: event.ExecutionQueued, Payload: e}
	if err := s.Store.Append(record); err != nil {
		return nil, err
	}
	if s.Index != nil {
		s.Index.Apply(record)
	}
	s.Executions[id] = e
	return e, nil
}
func (s *Service) ConfirmExecution(id string) error { return s.updateExecution(id, ExecConfirmed, "") }
func (s *Service) TimeoutExecution(id, reason string) error {
	e := s.Executions[id]
	if e == nil {
		return fmt.Errorf("execution not found")
	}
	if e.Status == ExecConfirmed || e.Status == ExecCancelled {
		return nil
	}
	e.Attempts++
	e.Failure = reason
	return s.updateExecution(id, ExecTimedOut, reason)
}
func (s *Service) CancelExecution(id string) error { return s.updateExecution(id, ExecCancelled, "") }
func (s *Service) RetryExecution(id string) error {
	e := s.Executions[id]
	if e == nil {
		return fmt.Errorf("execution not found")
	}
	if e.Status != ExecTimedOut {
		return fmt.Errorf("execution not retryable")
	}
	e.Status = ExecQueued
	e.Attempts++
	e.UpdatedAt = time.Now().UTC()
	record := event.Record{Time: e.UpdatedAt, AggregateID: e.PlanID, Type: event.ExecutionRetried, Payload: e}
	if err := s.Store.Append(record); err != nil {
		return err
	}
	if s.Index != nil {
		s.Index.Apply(record)
	}
	return nil
}
func (s *Service) updateExecution(id string, st ExecutionStatus, reason string) error {
	e := s.Executions[id]
	if e == nil {
		return fmt.Errorf("execution not found")
	}
	if e.Status == st {
		return nil
	}
	e.Status = st
	e.Failure = reason
	e.UpdatedAt = time.Now().UTC()
	typ := event.ExecutionConfirmed
	if st == ExecTimedOut {
		typ = event.ExecutionTimedOut
	}
	if st == ExecCancelled {
		typ = event.ExecutionCancelled
	}
	record := event.Record{Time: e.UpdatedAt, AggregateID: e.PlanID, Type: typ, Payload: e}
	if err := s.Store.Append(record); err != nil {
		return err
	}
	if s.Index != nil {
		s.Index.Apply(record)
	}
	return nil
}

var _ = domain.StatusExecuting
