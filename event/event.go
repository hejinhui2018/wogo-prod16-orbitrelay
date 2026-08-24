package event

import "time"

// Record is the append-only persisted event envelope.
type Record struct {
	Seq         uint64    `json:"seq"`
	Time        time.Time `json:"time"`
	AggregateID string    `json:"aggregate_id"`
	Type        string    `json:"type"`
	Payload     any       `json:"payload"`
}

const (
	ResourceCreated     = "resource.created"
	PlanCreated         = "plan.created"
	PlanStatusChanged   = "plan.status_changed"
	StepAdvanced        = "step.advanced"
	PlanFailed          = "plan.failed"
	RequestCreated      = "request.created"
	ResourceRegistered  = "resource.registered"
	StepStarted         = "step.started"
	StepFailed          = "step.failed"
	ExecutionQueued     = "execution.queued"
	ExecutionConfirmed  = "execution.confirmed"
	ExecutionTimedOut   = "execution.timed_out"
	ExecutionRetried    = "execution.retried"
	ExecutionCancelled  = "execution.cancelled"
	CommandQueued       = "command.queued"
	CommandSent         = "command.sent"
	CommandAcked        = "command.acked"
	CommandTimedOut     = "command.timed_out"
	CommandRetried      = "command.retried"
	CommandCancelled    = "command.cancelled"
	TelemetryReceived   = "telemetry.received"
	PlanNoteAdded       = "plan.note_added"
	SatelliteRegistered = "satellite.registered"
	StationRegistered   = "station.registered"
	WindowRegistered    = "window.registered"
)
