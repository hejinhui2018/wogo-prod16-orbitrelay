package domain

import "time"

// PlanStatus is the lifecycle of an observation plan.
type PlanStatus string

const (
	StatusDraft     PlanStatus = "draft"
	StatusPlanned   PlanStatus = "planned"
	StatusReady     PlanStatus = "ready"
	StatusExecuting PlanStatus = "executing"
	StatusCompleted PlanStatus = "completed"
	StatusFailed    PlanStatus = "failed"
)

// StepStatus is the lifecycle of an execution step.
type StepStatus string

const (
	StepPending   StepStatus = "pending"
	StepRunning   StepStatus = "running"
	StepCompleted StepStatus = "completed"
	StepFailed    StepStatus = "failed"
)

// Step is one ordered operation in a plan.
type Step struct {
	ID, Name, Owner    string
	Order              int
	Status             StepStatus
	StartedAt, EndedAt *time.Time
	Summary            string
}

// Plan is the aggregate reconstructed from events.
type Plan struct {
	ID, RequestID        string
	Status               PlanStatus
	FailureReason        string
	Steps                []Step
	CreatedAt, UpdatedAt time.Time
}
