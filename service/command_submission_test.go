package service

import (
	"orbitrelay/recovery"
	"orbitrelay/store"
	"sync"
	"testing"
)

func TestConcurrentCommandSubmission(t *testing.T) {
	dir := t.TempDir()
	st, records, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	svc := New(st, records)
	input := CommandInput{ID: "command-window", PlanID: "plan-window", SatelliteID: "sat-window", StationID: "station-window", Payload: []byte("uplink"), MaxAttempts: 3}
	const callers = 32
	var wg sync.WaitGroup
	results := make(chan error, callers)
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, callErr := svc.QueueCommand(input)
			results <- callErr
		}()
	}
	wg.Wait()
	close(results)
	for callErr := range results {
		if callErr != nil {
			t.Fatal(callErr)
		}
	}

	persisted, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(persisted) != 1 {
		t.Fatalf("durable command records: got %d, want 1", len(persisted))
	}
	recovered := recovery.BuildIndex(persisted)
	if len(recovered.Commands) != 1 {
		t.Fatalf("recovered command batches: got %d, want 1", len(recovered.Commands))
	}
	reopened, records, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(reopened, records).Command(input.ID); err != nil {
		t.Fatalf("command missing after restart: %v", err)
	}
}
