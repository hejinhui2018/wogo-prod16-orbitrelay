package workflow

import (
	"fmt"
	"orbitrelay/domain"
)

// CanTransition enforces lifecycle ordering.
func CanTransition(a, b domain.PlanStatus) error {
	ok := map[domain.PlanStatus]domain.PlanStatus{domain.StatusDraft: domain.StatusPlanned, domain.StatusPlanned: domain.StatusReady, domain.StatusReady: domain.StatusExecuting, domain.StatusExecuting: domain.StatusCompleted}
	if ok[a] != b {
		return fmt.Errorf("invalid transition %s to %s", a, b)
	}
	return nil
}
