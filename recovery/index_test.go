package recovery

import (
	"orbitrelay/domain"
	"orbitrelay/event"
	"testing"
	"time"
)

func TestIndexProjectsResourcesCommandsAndTelemetry(t *testing.T) {
	now := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	command := domain.CommandBatch{ID: "cmd", PlanID: "plan", SatelliteID: "sat", StationID: "gs", Payload: []byte("X"), Status: domain.CommandQueued, Attempt: 1, MaxAttempts: 2, QueuedAt: now, UpdatedAt: now}
	frame := domain.TelemetryFrame{ID: "frame", SatelliteID: "sat", Sequence: 1, CapturedAt: now, Values: map[string]float64{"signal": 1}}
	records := []event.Record{{Seq: 1, Time: now, AggregateID: "sat", Type: event.SatelliteRegistered, Payload: domain.Satellite{ID: "sat"}}, {Seq: 2, Time: now, AggregateID: "cmd", Type: event.CommandQueued, Payload: command}, {Seq: 3, Time: now, AggregateID: "sat", Type: event.TelemetryReceived, Payload: frame}}
	index := BuildIndex(records)
	if index.Satellites["sat"].ID != "sat" || index.Commands["cmd"].Status != domain.CommandQueued || len(index.Telemetry["sat"]) != 1 {
		t.Fatalf("projection: %#v", index)
	}
	index.Apply(records[2])
	if len(index.Telemetry["sat"]) != 1 {
		t.Fatalf("duplicate telemetry was not ignored")
	}
}
