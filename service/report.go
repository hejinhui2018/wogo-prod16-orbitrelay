package service

import (
	"fmt"
	"orbitrelay/domain"
	"sort"
	"strings"
	"time"
)

type ResourceReport struct {
	Satellites  int       `json:"satellites"`
	Stations    int       `json:"stations"`
	Windows     int       `json:"windows"`
	Requests    int       `json:"requests"`
	GeneratedAt time.Time `json:"generated_at"`
}

func (r *Registry) Report() ResourceReport {
	a, b, c, d := r.Snapshot()
	return ResourceReport{len(a), len(b), len(c), len(d), time.Now().UTC()}
}
func (r *Registry) FindWindows(q domain.ResourceQuery) ([]domain.Window, error) {
	if err := q.Valid(); err != nil {
		return nil, err
	}
	_, _, ws, _ := r.Snapshot()
	out := []domain.Window{}
	for _, w := range ws {
		if q.SatelliteID != "" && w.SatelliteID != q.SatelliteID {
			continue
		}
		if q.StationID != "" && w.StationID != q.StationID {
			continue
		}
		if w.Start.Before(q.To) && q.From.Before(w.End) {
			out = append(out, w)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out, nil
}
func (s *Service) DescribePlan(id string) string {
	p := s.Plans[id]
	if p == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "plan=%s status=%s request=%s\n", p.ID, p.Status, p.RequestID)
	for _, x := range p.Steps {
		fmt.Fprintf(&b, "%d %s %s %s\n", x.Order, x.ID, x.Name, x.Status)
	}
	if p.FailureReason != "" {
		fmt.Fprintf(&b, "failure=%s\n", p.FailureReason)
	}
	return b.String()
}
func (s *Service) ValidatePlan(id string) error {
	p := s.Plans[id]
	if p == nil {
		return fmt.Errorf("plan not found")
	}
	if len(p.Steps) == 0 {
		return fmt.Errorf("plan has no steps")
	}
	for i, x := range p.Steps {
		if x.Order != i+1 || x.ID == "" || x.Name == "" {
			return fmt.Errorf("invalid step %d", i)
		}
	}
	return nil
}
func (s *Service) ReadyPlan(id string) error {
	if err := s.ValidatePlan(id); err != nil {
		return err
	}
	return s.transition(id, domain.StatusReady)
}
func (s *Service) ExecutePlan(id string) error {
	p := s.Plans[id]
	if p == nil {
		return fmt.Errorf("plan not found")
	}
	if p.Status == domain.StatusPlanned {
		if err := s.ReadyPlan(id); err != nil {
			return err
		}
	}
	if p.Status != domain.StatusReady {
		return fmt.Errorf("plan not ready")
	}
	return s.transition(id, domain.StatusExecuting)
}
