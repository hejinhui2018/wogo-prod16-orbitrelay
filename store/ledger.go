package store

import (
	"fmt"
	"orbitrelay/event"
	"sort"
)

// LedgerStats describes the durable journal without exposing its file handle.
type LedgerStats struct {
	Events       int            `json:"events"`
	FirstSeq     uint64         `json:"first_sequence"`
	LastSeq      uint64         `json:"last_sequence"`
	ByType       map[string]int `json:"by_type"`
	ByAggregate  map[string]int `json:"by_aggregate"`
	LastOccurred string         `json:"last_occurred"`
}

// Stats reads and summarizes the journal for operators and smoke checks.
func (s *JSONLStore) Stats() (LedgerStats, error) {
	records, err := s.Read()
	if err != nil {
		return LedgerStats{}, err
	}
	stats := LedgerStats{ByType: map[string]int{}, ByAggregate: map[string]int{}}
	if len(records) == 0 {
		return stats, nil
	}
	stats.Events = len(records)
	stats.FirstSeq = records[0].Seq
	stats.LastSeq = records[len(records)-1].Seq
	stats.LastOccurred = records[len(records)-1].Time.UTC().Format("2006-01-02T15:04:05.000000000Z")
	for _, record := range records {
		stats.ByType[record.Type]++
		stats.ByAggregate[record.AggregateID]++
	}
	return stats, nil
}

// ReadAfter reads a bounded sequence range for a cursor-based consumer.
func (s *JSONLStore) ReadAfter(after uint64, limit int) ([]event.Record, uint64, error) {
	if limit <= 0 {
		limit = 100
	}
	records, err := s.Read()
	if err != nil {
		return nil, 0, err
	}
	result := make([]event.Record, 0, limit)
	var next uint64
	for _, record := range records {
		if record.Seq <= after {
			continue
		}
		if len(result) == limit {
			next = record.Seq
			break
		}
		result = append(result, record)
	}
	return result, next, nil
}

// AppendBatch writes a logical group in order and reports the first failure.
// Each event is still individually fsync'ed by Append, so recovery can replay
// a complete prefix after a process crash.
func (s *JSONLStore) AppendBatch(envelopes []event.Envelope) error {
	if len(envelopes) == 0 {
		return fmt.Errorf("event batch is empty")
	}
	stats, err := s.Stats()
	if err != nil {
		return err
	}
	next := stats.LastSeq + 1
	for index, envelope := range envelopes {
		record, buildErr := envelope.Build(next + uint64(index))
		if buildErr != nil {
			return buildErr
		}
		if appendErr := s.Append(record); appendErr != nil {
			return fmt.Errorf("append batch item %d: %w", index, appendErr)
		}
	}
	return nil
}

// ValidateAll verifies sequence continuity independently from Open.
func (s *JSONLStore) ValidateAll() error {
	records, err := s.Read()
	if err != nil {
		return err
	}
	for index, record := range records {
		if err := event.Validate(record, uint64(index+1)); err != nil {
			return err
		}
	}
	return nil
}

// Aggregates returns stable aggregate IDs for a compact operator view.
func (s *JSONLStore) Aggregates() ([]string, error) {
	records, err := s.Read()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, record := range records {
		seen[record.AggregateID] = true
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, nil
}
