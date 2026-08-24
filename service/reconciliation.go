package service

import (
	"fmt"
	"orbitrelay/domain"
	"orbitrelay/event"
	"sort"
	"strings"
	"time"
)

// WorkItem is the operator-facing queue synthesized from durable projections.
type WorkItem struct {
	PlanID       string            `json:"plan_id"`
	RequestID    string            `json:"request_id"`
	Status       domain.PlanStatus `json:"status"`
	NextStep     *domain.Step      `json:"next_step,omitempty"`
	OpenCommands int               `json:"open_commands"`
	LastUpdate   time.Time         `json:"last_update"`
	Attention    string            `json:"attention"`
}

// ReconciliationSummary explains what a duty engineer should handle next.
type ReconciliationSummary struct {
	GeneratedAt time.Time  `json:"generated_at"`
	Pending     []WorkItem `json:"pending"`
	Completed   int        `json:"completed"`
	Failed      int        `json:"failed"`
}

// Reconcile builds a deterministic queue without mutating the domain state.
func (s *Service) Reconcile() ReconciliationSummary {
	s.mu.RLock()
	plans := make([]*domain.Plan, 0, len(s.Plans))
	for _, plan := range s.Plans {
		copy := *plan
		copy.Steps = append([]domain.Step(nil), plan.Steps...)
		plans = append(plans, &copy)
	}
	commands := make(map[string][]domain.CommandBatch)
	for _, command := range s.Commands {
		commands[command.PlanID] = append(commands[command.PlanID], *command)
	}
	s.mu.RUnlock()
	sort.Slice(plans, func(i, j int) bool { return plans[i].UpdatedAt.Before(plans[j].UpdatedAt) })
	summary := ReconciliationSummary{GeneratedAt: s.now(), Pending: []WorkItem{}}
	for _, plan := range plans {
		switch plan.Status {
		case domain.StatusCompleted:
			summary.Completed++
			continue
		case domain.StatusFailed:
			summary.Failed++
		}
		item := WorkItem{PlanID: plan.ID, RequestID: plan.RequestID, Status: plan.Status, LastUpdate: plan.UpdatedAt}
		for i := range plan.Steps {
			step := plan.Steps[i]
			if step.Status != domain.StepCompleted {
				copy := step
				item.NextStep = &copy
				break
			}
		}
		for _, command := range commands[plan.ID] {
			if !command.Terminal() {
				item.OpenCommands++
			}
		}
		item.Attention = attentionFor(item)
		summary.Pending = append(summary.Pending, item)
	}
	return summary
}

func attentionFor(item WorkItem) string {
	if item.Status == domain.StatusFailed {
		return "plan failure requires review"
	}
	if item.OpenCommands > 0 {
		return "awaiting command delivery"
	}
	if item.NextStep != nil && item.NextStep.Status == domain.StepRunning {
		return "step is running"
	}
	if item.NextStep != nil {
		return "step ready for operator"
	}
	return "plan requires lifecycle review"
}

// CompleteStep records a summary and advances the plan when its final step ends.
func (s *Service) CompleteStep(planID string, index int, summary string) error {
	if strings.TrimSpace(summary) == "" {
		return fmt.Errorf("step summary required")
	}
	if err := s.AdvanceStep(planID, index, summary); err != nil {
		return err
	}
	plan, err := s.PlanSnapshot(planID)
	if err != nil {
		return err
	}
	allDone := len(plan.Steps) > 0
	for _, step := range plan.Steps {
		if step.Status != domain.StepCompleted {
			allDone = false
			break
		}
	}
	if allDone && plan.Status == domain.StatusExecuting {
		return s.transition(planID, domain.StatusCompleted)
	}
	return nil
}

// StartExecution validates a plan and moves it to the executing state.
func (s *Service) StartExecution(planID string) error {
	plan, err := s.PlanSnapshot(planID)
	if err != nil {
		return err
	}
	if plan.Status == domain.StatusPlanned {
		if err := s.ReadyPlan(planID); err != nil {
			return err
		}
	}
	return s.ExecutePlan(planID)
}

// FailStep keeps the plan alive but marks one step for operator intervention.
func (s *Service) FailStep(planID string, index int, reason string) error {
	if strings.TrimSpace(reason) == "" {
		return fmt.Errorf("step failure reason required")
	}
	plan, err := s.PlanSnapshot(planID)
	if err != nil {
		return err
	}
	if index < 0 || index >= len(plan.Steps) {
		return fmt.Errorf("step index out of range")
	}
	now := s.now()
	if err := s.appendEventEnvelope(planID, event.StepFailed, map[string]any{"index": index, "reason": reason}, now); err != nil {
		return err
	}
	return nil
}

func (s *Service) appendEventEnvelope(aggregate, kind string, payload any, occurred time.Time) error {
	_, err := s.appendEvent(event.Envelope{AggregateID: aggregate, Type: kind, Payload: payload, OccurredAt: occurred})
	return err
}
