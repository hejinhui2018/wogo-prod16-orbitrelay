package recovery

import (
	"orbitrelay/event"
	"testing"
	"time"
)

func TestReplay(t *testing.T) {
	m := Replay([]event.Record{{Seq: 1, Time: time.Now(), AggregateID: "p", Type: event.PlanCreated}})
	if m["p"] == nil {
		t.Fatal()
	}
}
