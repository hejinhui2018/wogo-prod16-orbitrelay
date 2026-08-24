package store

import (
	"orbitrelay/event"
	"testing"
	"time"
)

func TestLedgerBatchCursorAndStats(t *testing.T) {
	st, _, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	if err := st.AppendBatch([]event.Envelope{{AggregateID: "p", Type: event.PlanCreated, Payload: map[string]string{"request_id": "r"}, OccurredAt: when}, {AggregateID: "p", Type: event.PlanNoteAdded, Payload: map[string]string{"note": "window=pass"}, OccurredAt: when.Add(time.Second)}}); err != nil {
		t.Fatal(err)
	}
	page, next, err := st.ReadAfter(0, 1)
	if err != nil || len(page) != 1 || next != 2 {
		t.Fatalf("cursor: %v %d %#v", err, next, page)
	}
	stats, err := st.Stats()
	if err != nil || stats.Events != 2 || stats.LastSeq != 2 || stats.ByType[event.PlanCreated] != 1 {
		t.Fatalf("stats: %v %#v", err, stats)
	}
	if err := st.ValidateAll(); err != nil {
		t.Fatal(err)
	}
}
