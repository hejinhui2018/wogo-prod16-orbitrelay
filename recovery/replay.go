package recovery

import (
	"encoding/json"
	"orbitrelay/domain"
	"orbitrelay/event"
)

// Replay reconstructs plans from event records.
func Replay(records []event.Record) map[string]*domain.Plan {
	plans := map[string]*domain.Plan{}
	for _, r := range records {
		switch r.Type {
		case event.PlanCreated:
			var p struct {
				RequestID string `json:"request_id"`
			}
			_ = json.Unmarshal(mustJSON(r.Payload), &p)
			plans[r.AggregateID] = &domain.Plan{ID: r.AggregateID, RequestID: p.RequestID, Status: domain.StatusDraft, CreatedAt: r.Time, UpdatedAt: r.Time}
		case event.PlanStatusChanged:
			if p := plans[r.AggregateID]; p != nil {
				var x struct {
					Status domain.PlanStatus `json:"status"`
					Steps  []domain.Step     `json:"steps"`
				}
				_ = json.Unmarshal(mustJSON(r.Payload), &x)
				p.Status = x.Status
				if len(x.Steps) > 0 {
					p.Steps = x.Steps
				}
				p.UpdatedAt = r.Time
			}
		case event.PlanFailed:
			if p := plans[r.AggregateID]; p != nil {
				var x struct {
					Reason string `json:"reason"`
				}
				_ = json.Unmarshal(mustJSON(r.Payload), &x)
				p.Status = domain.StatusFailed
				p.FailureReason = x.Reason
				p.UpdatedAt = r.Time
			}
		case event.StepStarted:
			if p := plans[r.AggregateID]; p != nil {
				var x struct {
					Index int    `json:"index"`
					Owner string `json:"owner"`
				}
				_ = json.Unmarshal(mustJSON(r.Payload), &x)
				if len(p.Steps) == 0 {
					p.Steps = make([]domain.Step, 5)
				}
				if x.Index >= 0 && x.Index < len(p.Steps) {
					p.Steps[x.Index].Status = domain.StepRunning
					p.Steps[x.Index].Owner = x.Owner
				}
			}
		case event.StepAdvanced:
			if p := plans[r.AggregateID]; p != nil {
				var x struct {
					Index   int               `json:"index"`
					Status  domain.StepStatus `json:"status"`
					Summary string            `json:"summary"`
				}
				_ = json.Unmarshal(mustJSON(r.Payload), &x)
				if len(p.Steps) == 0 {
					p.Steps = make([]domain.Step, 5)
				}
				if x.Index >= 0 && x.Index < len(p.Steps) {
					p.Steps[x.Index].Status = x.Status
					p.Steps[x.Index].Summary = x.Summary
				}
			}
		case event.RequestCreated:
			// Request records are projected by recovery.Index; retaining this case
			// documents that plan replay deliberately owns only plan aggregates.
		}
	}
	return plans
}
func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }
