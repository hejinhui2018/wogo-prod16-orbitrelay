package service

import (
	"fmt"
	"orbitrelay/domain"
	"orbitrelay/event"
	"orbitrelay/recovery"
	"sort"
	"strings"
	"time"
)

// IntegrityIssue identifies a recoverable domain inconsistency.
type IntegrityIssue struct {
	AggregateID string `json:"aggregate_id"`
	Code        string `json:"code"`
	Message     string `json:"message"`
}

// IntegrityReport is emitted by the CLI recovery check and health endpoint.
type IntegrityReport struct {
	CheckedAt time.Time        `json:"checked_at"`
	Events    int              `json:"events"`
	Plans     int              `json:"plans"`
	Commands  int              `json:"commands"`
	Issues    []IntegrityIssue `json:"issues"`
}

// CheckIntegrity verifies journal, plan projections, resources and command state.
func (s *Service) CheckIntegrity() (IntegrityReport, error) {
	report := IntegrityReport{CheckedAt: s.now(), Issues: []IntegrityIssue{}}
	if err := s.Store.ValidateAll(); err != nil {
		return report, err
	}
	records, err := s.Store.Read()
	if err != nil {
		return report, err
	}
	report.Events = len(records)
	s.mu.RLock()
	report.Plans = len(s.Plans)
	report.Commands = len(s.Commands)
	for id, plan := range s.Plans {
		if issue := validatePlan(id, plan); issue != nil {
			report.Issues = append(report.Issues, *issue)
		}
	}
	for id, command := range s.Commands {
		if issue := validateCommand(id, command); issue != nil {
			report.Issues = append(report.Issues, *issue)
		}
	}
	s.mu.RUnlock()
	sort.Slice(report.Issues, func(i, j int) bool { return report.Issues[i].AggregateID < report.Issues[j].AggregateID })
	return report, nil
}

func validatePlan(id string, plan *domain.Plan) *IntegrityIssue {
	if plan == nil {
		return &IntegrityIssue{AggregateID: id, Code: "nil_plan", Message: "plan projection is nil"}
	}
	if strings.TrimSpace(plan.ID) == "" || plan.ID != id {
		return &IntegrityIssue{AggregateID: id, Code: "plan_id", Message: "plan identifier does not match map key"}
	}
	if plan.Status != domain.StatusDraft && len(plan.Steps) == 0 {
		return &IntegrityIssue{AggregateID: id, Code: "steps_missing", Message: "non-draft plan has no execution steps"}
	}
	for index, step := range plan.Steps {
		if step.Order != index+1 || step.ID == "" || step.Name == "" {
			return &IntegrityIssue{AggregateID: id, Code: "step_order", Message: fmt.Sprintf("step %d is not ordered", index)}
		}
	}
	return nil
}

func validateCommand(id string, command *domain.CommandBatch) *IntegrityIssue {
	if command == nil {
		return &IntegrityIssue{AggregateID: id, Code: "nil_command", Message: "command projection is nil"}
	}
	if command.ID != id || command.Attempt < 1 || command.MaxAttempts < command.Attempt {
		return &IntegrityIssue{AggregateID: id, Code: "command_attempt", Message: "command attempt metadata is invalid"}
	}
	return nil
}

// RebuildFromStore discards transient projections and reconstructs them from JSONL.
func (s *Service) RebuildFromStore() error {
	records, err := s.Store.Read()
	if err != nil {
		return err
	}
	index := recovery.BuildIndex(records)
	s.mu.Lock()
	s.Index = index
	s.Plans = recovery.Replay(records)
	s.Telemetry = index.Telemetry
	s.Commands = map[string]*domain.CommandBatch{}
	for id, command := range index.Commands {
		copy := command
		s.Commands[id] = &copy
	}
	s.mu.Unlock()
	return nil
}

// EventTypes returns a deterministic type histogram for support bundles.
func (s *Service) EventTypes() (map[string]int, error) {
	records, err := s.Store.Read()
	if err != nil {
		return nil, err
	}
	types := map[string]int{}
	for _, record := range records {
		types[record.Type]++
	}
	return types, nil
}

// EventForPlan returns all events for a plan, including non-plan execution events.
func (s *Service) EventForPlan(planID string) ([]event.Record, error) {
	if strings.TrimSpace(planID) == "" {
		return nil, fmt.Errorf("plan id required")
	}
	records, err := s.Store.Read()
	if err != nil {
		return nil, err
	}
	result := make([]event.Record, 0)
	for _, record := range records {
		if record.AggregateID == planID {
			result = append(result, record)
		}
	}
	return result, nil
}
