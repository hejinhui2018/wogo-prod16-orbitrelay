package service

import (
	"orbitrelay/domain"
	"orbitrelay/store"
	"testing"
	"time"
)

func TestOperationalLifecycleSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	st, records, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	svc := New(st, records)
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := svc.RegisterResources(domain.Satellite{ID: "sat-1", Name: "Aurora", CreatedAt: base}, domain.GroundStation{ID: "gs-1", Name: "North", Capabilities: []string{"x-band"}, CreatedAt: base}, domain.Window{ID: "pass-1", SatelliteID: "sat-1", StationID: "gs-1", Start: base.Add(time.Hour), End: base.Add(2 * time.Hour), Capacity: 4, CreatedAt: base}); err != nil {
		t.Fatal(err)
	}
	request := domain.ObservationRequest{ID: "req-1", SatelliteID: "sat-1", StationID: "gs-1", WindowID: "pass-1", Name: "aurora scan", Priority: 2, RequiredCapability: "x-band", IdempotencyKey: "idem-1", CreatedAt: base}
	if err := svc.SubmitRequest(request); err != nil {
		t.Fatal(err)
	}
	decision, err := svc.AllocateRequest("req-1", "plan-1")
	if err != nil || decision.WindowID != "pass-1" {
		t.Fatalf("allocation: %v %#v", err, decision)
	}
	if err := svc.StartExecution("plan-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.IngestTelemetry(TelemetryInput{ID: "frame-1", SatelliteID: "sat-1", StationID: "gs-1", PlanID: "plan-1", Sequence: 1, CapturedAt: base.Add(90 * time.Minute), Values: map[string]float64{"signal": 7}, Flags: []string{"nominal"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.QueueCommand(CommandInput{ID: "cmd-1", PlanID: "plan-1", SatelliteID: "sat-1", StationID: "gs-1", Payload: []byte("OPEN"), MaxAttempts: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SendCommand("cmd-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.TimeoutCommand("cmd-1", "no acknowledgement"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RetryCommand("cmd-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SendCommand("cmd-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AcknowledgeCommand("cmd-1", "ACK-7"); err != nil {
		t.Fatal(err)
	}
	report, err := svc.CheckIntegrity()
	if err != nil || len(report.Issues) != 0 {
		t.Fatalf("integrity: %v %#v", err, report)
	}

	reopened, records, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	recovered := New(reopened, records)
	if _, err := recovered.TelemetrySummary("sat-1"); err != nil {
		t.Fatal(err)
	}
	command, err := recovered.Command("cmd-1")
	if err != nil || command.Status != domain.CommandAcked || command.Attempt != 2 {
		t.Fatalf("command recovery: %v %#v", err, command)
	}
	if recovered.Plans["plan-1"] == nil || recovered.Plans["plan-1"].Status != domain.StatusExecuting {
		t.Fatalf("plan recovery: %#v", recovered.Plans["plan-1"])
	}
}
