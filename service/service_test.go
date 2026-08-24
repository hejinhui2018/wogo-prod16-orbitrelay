package service

import (
	"orbitrelay/store"
	"testing"
)

func TestPlanAndStep(t *testing.T) {
	st, rs, e := store.Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	s := New(st, rs)
	if e = s.CreatePlan("p", "r"); e != nil {
		t.Fatal(e)
	}
	s.Plans["p"] = nil
	_ = s
}
