package service

import (
	"orbitrelay/domain"
	"orbitrelay/event"
	"sort"
	"sync"
	"time"
)

type Metrics struct {
	mu                                  sync.RWMutex
	Created, Completed, Failed, Retried int
	LastEvent                           time.Time
}

func (m *Metrics) Observe(r event.Record) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.LastEvent = r.Time
	switch r.Type {
	case event.PlanCreated:
		m.Created++
	case event.PlanFailed:
		m.Failed++
	case event.ExecutionRetried:
		m.Retried++
	case event.PlanStatusChanged:
		m.Completed++
	}
}

type MetricsView struct {
	Created, Completed, Failed, Retried int
	LastEvent                           time.Time
}

func (m *Metrics) Snapshot() MetricsView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return MetricsView{m.Created, m.Completed, m.Failed, m.Retried, m.LastEvent}
}

type PlanFilter struct {
	Status    domain.PlanStatus
	RequestID string
	From, To  time.Time
	Limit     int
}

func (s *Service) ListPlans(f PlanFilter) []*domain.Plan {
	out := []*domain.Plan{}
	for _, p := range s.Plans {
		if f.Status != "" && p.Status != f.Status {
			continue
		}
		if f.RequestID != "" && p.RequestID != f.RequestID {
			continue
		}
		if !f.From.IsZero() && p.CreatedAt.Before(f.From) {
			continue
		}
		if !f.To.IsZero() && p.CreatedAt.After(f.To) {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	if f.Limit > 0 && len(out) > f.Limit {
		out = out[:f.Limit]
	}
	return out
}
func (s *Service) PlanSummary(id string) map[string]any {
	p := s.Plans[id]
	if p == nil {
		return nil
	}
	counts := map[domain.StepStatus]int{}
	for _, st := range p.Steps {
		counts[st.Status]++
	}
	return map[string]any{"id": p.ID, "status": p.Status, "request_id": p.RequestID, "failure_reason": p.FailureReason, "steps": len(p.Steps), "step_status": counts, "updated_at": p.UpdatedAt}
}
