package planner

import (
	"fmt"
	"orbitrelay/domain"
)

// Conflict checks whether a window overlaps any existing request window.
func Conflict(w domain.Window, existing []domain.ObservationRequest, windows map[string]domain.Window) error {
	for _, r := range existing {
		if x, ok := windows[r.WindowID]; ok && x.SatelliteID == w.SatelliteID && x.StationID == w.StationID && w.Start.Before(x.End) && x.Start.Before(w.End) {
			return fmt.Errorf("window conflict with request %s", r.ID)
		}
	}
	return nil
}

// BuildSteps creates the standard ordered execution sequence.
func BuildSteps() []domain.Step {
	names := []string{"prepare", "uplink", "acquire", "downlink", "archive"}
	out := make([]domain.Step, len(names))
	for i, n := range names {
		out[i] = domain.Step{ID: fmt.Sprintf("step-%d", i+1), Name: n, Order: i + 1, Status: domain.StepPending}
	}
	return out
}
