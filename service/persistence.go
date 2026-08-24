package service

import (
	"fmt"
	"orbitrelay/domain"
	"orbitrelay/event"
	"orbitrelay/recovery"
	"time"
)

// appendEvent is the single write path for the newer service operations. It
// updates projections only after the journal confirms the durable append.
func (s *Service) appendEvent(envelope event.Envelope) (event.Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.appendEventLocked(envelope)
}

// appendEventLocked performs the durable append and projection update while the
// caller already holds s.mu for writing. It exists so that idempotency checks
// (e.g. command dedupe) can guard the append under the same lock that guards
// the in-memory map, closing the check-then-append window that previously let
// two concurrent submissions of the same command id both persist a queued event.
func (s *Service) appendEventLocked(envelope event.Envelope) (event.Record, error) {
	if s.Store == nil {
		return event.Record{}, fmt.Errorf("event store unavailable")
	}
	stats, err := s.Store.Stats()
	if err != nil {
		return event.Record{}, err
	}
	record, err := envelope.Build(stats.LastSeq + 1)
	if err != nil {
		return event.Record{}, err
	}
	if err := s.Store.Append(record); err != nil {
		return event.Record{}, err
	}
	if s.Index == nil {
		s.Index = recovery.NewIndex()
	}
	s.Index.Apply(record)
	if s.Metrics == nil {
		s.Metrics = &Metrics{}
	}
	s.Metrics.Observe(record)
	return record, nil
}

// EventHistory returns a defensive copy for an aggregate audit screen.
func (s *Service) EventHistory(aggregate string, after uint64, limit int) ([]event.Record, uint64, error) {
	if aggregate == "" {
		return nil, 0, fmt.Errorf("aggregate is required")
	}
	records, err := s.Store.Read()
	if err != nil {
		return nil, 0, err
	}
	filtered := make([]event.Record, 0, len(records))
	for _, record := range records {
		if record.AggregateID == aggregate && record.Seq > after {
			filtered = append(filtered, record)
		}
	}
	if limit <= 0 {
		limit = 100
	}
	var next uint64
	if len(filtered) > limit {
		next = filtered[limit].Seq
		filtered = filtered[:limit]
	}
	return filtered, next, nil
}

// DurableHealth validates the journal and reports its current sequence.
func (s *Service) DurableHealth() (map[string]any, error) {
	if err := s.Store.ValidateAll(); err != nil {
		return nil, err
	}
	stats, err := s.Store.Stats()
	if err != nil {
		return nil, err
	}
	return map[string]any{"status": "ok", "events": stats.Events, "last_sequence": stats.LastSeq, "checked_at": time.Now().UTC()}, nil
}

// PlanSnapshot returns a copy so HTTP callers cannot mutate live state.
func (s *Service) PlanSnapshot(id string) (*domain.Plan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	plan := s.Plans[id]
	if plan == nil {
		return nil, fmt.Errorf("plan %s not found", id)
	}
	copy := *plan
	copy.Steps = append([]domain.Step(nil), plan.Steps...)
	return &copy, nil
}

// MetricsSnapshot returns a stable immutable view for health and dashboards.
func (s *Service) MetricsSnapshot() MetricsView {
	s.mu.RLock()
	metrics := s.Metrics
	s.mu.RUnlock()
	if metrics == nil {
		return MetricsView{}
	}
	return metrics.Snapshot()
}
