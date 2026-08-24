package service

import (
	"fmt"
	"orbitrelay/domain"
	"orbitrelay/event"
	"strings"
)

// CommandInput is the request accepted by operational transports.
type CommandInput struct {
	ID, PlanID, SatelliteID, StationID string
	Payload                            []byte
	MaxAttempts                        int
}

// QueueCommand creates a durable command batch and is idempotent by ID.
//
// The dedupe check, durable append and projection update run under one write
// lock so that two duty engineers submitting the same command id from separate
// consoles during the same pass window cannot both persist a command.queued
// event. The previous read-check / unlock / append / write-lock sequence left a
// window in which both requests observed an empty map and each appended, which
// duplicated the batch on the journal and (after restart) on the ground station.
func (s *Service) QueueCommand(input CommandInput) (domain.CommandBatch, error) {
	commandID := strings.TrimSpace(input.ID)
	if commandID == "" {
		return domain.CommandBatch{}, fmt.Errorf("command id required")
	}

	command := domain.CommandBatch{ID: commandID, PlanID: strings.TrimSpace(input.PlanID), SatelliteID: strings.TrimSpace(input.SatelliteID), StationID: strings.TrimSpace(input.StationID), Payload: append([]byte(nil), input.Payload...), Status: domain.CommandQueued, Attempt: 1, MaxAttempts: input.MaxAttempts, QueuedAt: s.now(), UpdatedAt: s.now()}
	if command.MaxAttempts == 0 {
		command.MaxAttempts = 3
	}
	if err := command.Validate(); err != nil {
		return domain.CommandBatch{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if existing := s.Commands[commandID]; existing != nil {
		copy := *existing
		return copy, nil
	}
	if _, err := s.appendEventLocked(event.Envelope{AggregateID: command.PlanID, Type: event.CommandQueued, Payload: command, OccurredAt: command.QueuedAt}); err != nil {
		return domain.CommandBatch{}, err
	}
	if s.Commands == nil {
		s.Commands = map[string]*domain.CommandBatch{}
	}
	stored := command
	s.Commands[command.ID] = &stored
	return command, nil
}

// SendCommand moves a queued or retried command to the in-flight state.
func (s *Service) SendCommand(id string) (domain.CommandBatch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	command := s.Commands[id]
	if command == nil {
		return domain.CommandBatch{}, fmt.Errorf("command %s not found", id)
	}
	return s.changeCommandLocked(command, domain.CommandSent, "")
}

// AcknowledgeCommand marks a command as delivered by the satellite.
func (s *Service) AcknowledgeCommand(id, ackCode string) (domain.CommandBatch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	command := s.Commands[id]
	if command == nil {
		return domain.CommandBatch{}, fmt.Errorf("command %s not found", id)
	}
	if command.Status == domain.CommandAcked {
		copy := *command
		return copy, nil
	}
	return s.changeCommandLocked(command, domain.CommandAcked, ackCode)
}

// TimeoutCommand records a failed delivery attempt.
func (s *Service) TimeoutCommand(id, reason string) (domain.CommandBatch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	command := s.Commands[id]
	if command == nil {
		return domain.CommandBatch{}, fmt.Errorf("command %s not found", id)
	}
	return s.changeCommandLocked(command, domain.CommandTimedOut, reason)
}

// RetryCommand requeues a timed-out command while respecting its retry budget.
func (s *Service) RetryCommand(id string) (domain.CommandBatch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	command := s.Commands[id]
	if command == nil {
		return domain.CommandBatch{}, fmt.Errorf("command %s not found", id)
	}
	if command.Status != domain.CommandTimedOut {
		return domain.CommandBatch{}, fmt.Errorf("command %s is not timed out", id)
	}
	if command.Attempt >= command.MaxAttempts {
		return domain.CommandBatch{}, fmt.Errorf("command %s retry budget exhausted", id)
	}
	return s.changeCommandLocked(command, domain.CommandQueued, "retry")
}

// CancelCommand prevents further delivery transitions.
func (s *Service) CancelCommand(id string) (domain.CommandBatch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	command := s.Commands[id]
	if command == nil {
		return domain.CommandBatch{}, fmt.Errorf("command %s not found", id)
	}
	return s.changeCommandLocked(command, domain.CommandCancelled, "operator cancelled")
}

// Command returns a defensive copy for API responses.
func (s *Service) Command(id string) (domain.CommandBatch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	command := s.Commands[id]
	if command == nil {
		return domain.CommandBatch{}, fmt.Errorf("command %s not found", id)
	}
	copy := *command
	copy.Payload = append([]byte(nil), command.Payload...)
	return copy, nil
}

// CommandsForPlan returns stable command order for a plan's audit screen.
func (s *Service) CommandsForPlan(planID string) []domain.CommandBatch {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.CommandBatch, 0)
	for _, command := range s.Commands {
		if command.PlanID != planID {
			continue
		}
		copy := *command
		copy.Payload = append([]byte(nil), command.Payload...)
		result = append(result, copy)
	}
	for i := 1; i < len(result); i++ {
		for j := i; j > 0 && result[j].ID < result[j-1].ID; j-- {
			result[j], result[j-1] = result[j-1], result[j]
		}
	}
	return result
}

// changeCommandLocked applies a state transition under the caller's write lock.
// Holding s.mu across the status check, durable append and projection update
// guarantees that a transition is observed and persisted by exactly one caller,
// so parallel send/ack/timeout attempts on the same batch cannot both advance
// it (which would otherwise double-uplink the command). The timeout->retry
// budget and the queued->sent guard are preserved.
func (s *Service) changeCommandLocked(current *domain.CommandBatch, target domain.CommandStatus, reason string) (domain.CommandBatch, error) {
	if current == nil {
		return domain.CommandBatch{}, fmt.Errorf("command not found")
	}
	if current.Status == target {
		copy := *current
		return copy, nil
	}
	if !domain.CanCommandTransition(current.Status, target) {
		return domain.CommandBatch{}, fmt.Errorf("command transition %s to %s is not allowed", current.Status, target)
	}
	updated := *current
	updated.Status = target
	updated.Failure = reason
	updated.UpdatedAt = s.now()
	if target == domain.CommandQueued {
		updated.Attempt++
	}
	typ := commandEvent(target)
	if _, err := s.appendEventLocked(event.Envelope{AggregateID: updated.PlanID, Type: typ, Payload: updated, OccurredAt: updated.UpdatedAt}); err != nil {
		return domain.CommandBatch{}, err
	}
	if s.Commands == nil {
		s.Commands = map[string]*domain.CommandBatch{}
	}
	stored := updated
	s.Commands[current.ID] = &stored
	return updated, nil
}

func commandEvent(status domain.CommandStatus) string {
	switch status {
	case domain.CommandSent:
		return event.CommandSent
	case domain.CommandAcked:
		return event.CommandAcked
	case domain.CommandTimedOut:
		return event.CommandTimedOut
	case domain.CommandQueued:
		return event.CommandRetried
	case domain.CommandCancelled:
		return event.CommandCancelled
	default:
		return event.CommandQueued
	}
}
