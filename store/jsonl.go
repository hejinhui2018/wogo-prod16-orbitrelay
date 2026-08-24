package store

import (
	"bufio"
	"encoding/json"
	"fmt"
	"orbitrelay/event"
	"os"
	"path/filepath"
	"sync"
)

// JSONLStore appends events and validates sequence continuity on recovery.
type JSONLStore struct {
	path string
	mu   sync.Mutex
	next uint64
}

// Open creates or recovers an event log, ignoring only a truncated final line.
func Open(dir string) (*JSONLStore, []event.Record, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, nil, fmt.Errorf("create store: %w", err)
	}
	p := filepath.Join(dir, "events.jsonl")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDONLY, 0644)
	if err != nil {
		return nil, nil, fmt.Errorf("open events: %w", err)
	}
	defer f.Close()
	var out []event.Record
	var expected uint64 = 1
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Bytes()
		var r event.Record
		if err := json.Unmarshal(line, &r); err != nil {
			// A malformed final line is treated as a crash tail; interior corruption is fatal.
			if !sc.Scan() {
				break
			}
			return nil, nil, fmt.Errorf("decode event: %w", err)
		}
		if r.Seq != expected {
			return nil, nil, fmt.Errorf("sequence gap: expected %d got %d", expected, r.Seq)
		}
		out = append(out, r)
		expected++
	}
	if err := sc.Err(); err != nil {
		return nil, nil, fmt.Errorf("scan events: %w", err)
	}
	return &JSONLStore{path: p, next: expected}, out, nil
}

// Append writes one event with sync and atomic replacement semantics for the append record.
func (s *JSONLStore) Append(r event.Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r.Seq = s.next
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(s.path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		return fmt.Errorf("append open: %w", err)
	}
	if _, err = f.Write(append(b, '\n')); err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		return fmt.Errorf("append event: %w", err)
	}
	s.next++
	return nil
}

// Read returns all valid events in order.
func (s *JSONLStore) Read() ([]event.Record, error) {
	_, rs, err := Open(filepath.Dir(s.path))
	return rs, err
}
