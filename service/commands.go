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
func (s *Service) QueueCommand(input CommandInput) (domain.CommandBatch, error) {
	commandID := strings.TrimSpace(input.ID)
	s.mu.RLock()
	if existing := s.Commands[commandID]; existing != nil {
		copy := *existing
		s.mu.RUnlock()
		return copy, nil
	}
	s.mu.RUnlock()

	command := domain.CommandBatch{ID: commandID, PlanID: strings.TrimSpace(input.PlanID), SatelliteID: strings.TrimSpace(input.SatelliteID), StationID: strings.TrimSpace(input.StationID), Payload: append([]byte(nil), input.Payload...), Status: domain.CommandQueued, Attempt: 1, MaxAttempts: input.MaxAttempts, QueuedAt: s.now(), UpdatedAt: s.now()}
	if command.MaxAttempts == 0 {
		command.MaxAttempts = 3
	}
	if err := command.Validate(); err != nil {
		return domain.CommandBatch{}, err
	}
	if _, err := s.appendEvent(event.Envelope{AggregateID: command.PlanID, Type: event.CommandQueued, Payload: command, OccurredAt: command.QueuedAt}); err != nil {
		return domain.CommandBatch{}, err
	}
	s.mu.Lock()
	if s.Commands == nil {
		s.Commands = map[string]*domain.CommandBatch{}
	}
	copy := command
	s.Commands[command.ID] = &copy
	s.mu.Unlock()
	return command, nil
}

// SendCommand moves a queued or retried command to the in-flight state.
func (s *Service) SendCommand(id string) (domain.CommandBatch, error) {
	return s.changeCommand(id, domain.CommandSent, "")
}

// AcknowledgeCommand marks a command as delivered by the satellite.
func (s *Service) AcknowledgeCommand(id, ackCode string) (domain.CommandBatch, error) {
	s.mu.RLock()
	command := s.Commands[id]
	if command == nil {
		s.mu.RUnlock()
		return domain.CommandBatch{}, fmt.Errorf("command %s not found", id)
	}
	if command.Status == domain.CommandAcked {
		copy := *command
		s.mu.RUnlock()
		return copy, nil
	}
	s.mu.RUnlock()
	return s.changeCommand(id, domain.CommandAcked, ackCode)
}

// TimeoutCommand records a failed delivery attempt.
func (s *Service) TimeoutCommand(id, reason string) (domain.CommandBatch, error) {
	return s.changeCommand(id, domain.CommandTimedOut, reason)
}

// RetryCommand requeues a timed-out command while respecting its retry budget.
func (s *Service) RetryCommand(id string) (domain.CommandBatch, error) {
	s.mu.RLock()
	command := s.Commands[id]
	if command == nil {
		s.mu.RUnlock()
		return domain.CommandBatch{}, fmt.Errorf("command %s not found", id)
	}
	if command.Status != domain.CommandTimedOut {
		s.mu.RUnlock()
		return domain.CommandBatch{}, fmt.Errorf("command %s is not timed out", id)
	}
	if command.Attempt >= command.MaxAttempts {
		s.mu.RUnlock()
		return domain.CommandBatch{}, fmt.Errorf("command %s retry budget exhausted", id)
	}
	s.mu.RUnlock()
	return s.changeCommand(id, domain.CommandQueued, "retry")
}

// CancelCommand prevents further delivery transitions.
func (s *Service) CancelCommand(id string) (domain.CommandBatch, error) {
	return s.changeCommand(id, domain.CommandCancelled, "operator cancelled")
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

func (s *Service) changeCommand(id string, target domain.CommandStatus, reason string) (domain.CommandBatch, error) {
	s.mu.RLock()
	current := s.Commands[id]
	if current == nil {
		s.mu.RUnlock()
		return domain.CommandBatch{}, fmt.Errorf("command %s not found", id)
	}
	copy := *current
	s.mu.RUnlock()
	if copy.Status == target {
		return copy, nil
	}
	if !domain.CanCommandTransition(copy.Status, target) {
		return domain.CommandBatch{}, fmt.Errorf("command transition %s to %s is not allowed", copy.Status, target)
	}
	copy.Status = target
	copy.Failure = reason
	copy.UpdatedAt = s.now()
	if target == domain.CommandQueued {
		copy.Attempt++
	}
	typ := commandEvent(target)
	if _, err := s.appendEvent(event.Envelope{AggregateID: copy.PlanID, Type: typ, Payload: copy, OccurredAt: copy.UpdatedAt}); err != nil {
		return domain.CommandBatch{}, err
	}
	s.mu.Lock()
	if s.Commands == nil {
		s.Commands = map[string]*domain.CommandBatch{}
	}
	updated := copy
	s.Commands[id] = &updated
	s.mu.Unlock()
	return copy, nil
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
