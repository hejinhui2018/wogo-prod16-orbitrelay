package event

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Envelope is a strongly typed event builder used by services.
type Envelope struct {
	AggregateID string
	Type        string
	Payload     any
	OccurredAt  time.Time
	Correlation string
}

// Build creates a validated event record with the supplied sequence.
func (e Envelope) Build(seq uint64) (Record, error) {
	if strings.TrimSpace(e.AggregateID) == "" || strings.TrimSpace(e.Type) == "" {
		return Record{}, fmt.Errorf("event aggregate and type required")
	}
	if e.OccurredAt.IsZero() {
		e.OccurredAt = time.Now().UTC()
	}
	return Record{Seq: seq, Time: e.OccurredAt.UTC(), AggregateID: e.AggregateID, Type: e.Type, Payload: e.Payload}, nil
}

// Validate checks the invariants needed by replay and audit tools.
func Validate(r Record, expected uint64) error {
	if r.Seq != expected {
		return fmt.Errorf("event sequence expected %d got %d", expected, r.Seq)
	}
	if r.Time.IsZero() || strings.TrimSpace(r.AggregateID) == "" || strings.TrimSpace(r.Type) == "" {
		return fmt.Errorf("event envelope is incomplete")
	}
	return nil
}

// As converts a JSON-backed payload into a typed value.
func As[T any](r Record, dst *T) error {
	b, err := json.Marshal(r.Payload)
	if err != nil {
		return fmt.Errorf("encode %s: %w", r.Type, err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("decode %s: %w", r.Type, err)
	}
	return nil
}
