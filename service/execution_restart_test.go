package service

import (
	"orbitrelay/store"
	"testing"
)

func TestExecutionStateAfterRestart(t *testing.T) {
	dir := t.TempDir()
	st, records, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	svc := New(st, records)
	if err := svc.CreatePlan("plan-restart", "request-restart"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Plan("plan-restart"); err != nil {
		t.Fatal(err)
	}
	execution, err := svc.QueueExecution("plan-restart", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ConfirmExecution(execution.ID); err != nil {
		t.Fatal(err)
	}
	reopened, records, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	recovered := New(reopened, records)
	got := recovered.Executions[execution.ID]
	if got == nil || got.Status != ExecConfirmed {
		t.Fatalf("execution state after restart: %#v", got)
	}
}
