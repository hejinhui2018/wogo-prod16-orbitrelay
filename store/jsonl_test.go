package store

import (
	"orbitrelay/event"
	"os"
	"testing"
	"time"
)

func TestAppendRecover(t *testing.T) {
	d := t.TempDir()
	s, rs, e := Open(d)
	if e != nil || len(rs) != 0 {
		t.Fatal(e)
	}
	if e = s.Append(event.Record{Time: time.Now(), AggregateID: "p", Type: event.PlanCreated}); e != nil {
		t.Fatal(e)
	}
	_, rs, e = Open(d)
	if e != nil || len(rs) != 1 {
		t.Fatalf("%v %d", e, len(rs))
	}
	_ = os.RemoveAll(d)
}
