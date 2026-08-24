package planner

import (
	"fmt"
	"orbitrelay/domain"
	"sort"
	"strings"
	"time"
)

// Allocation is the decision recorded when a request receives a pass window.
type Allocation struct {
	RequestID, WindowID, SatelliteID, StationID string
	Score                                       int
	Reason                                      string
	DecidedAt                                   time.Time
}

// Candidate describes why a window can or cannot serve a request.
type Candidate struct {
	Window  domain.Window `json:"window"`
	Score   int           `json:"score"`
	Allowed bool          `json:"allowed"`
	Reason  string        `json:"reason"`
}

// RankCandidates validates capability and returns stable priority order.
func RankCandidates(req domain.ObservationRequest, windows []domain.Window, stations map[string]domain.GroundStation) []Candidate {
	out := make([]Candidate, 0, len(windows))
	for _, window := range windows {
		candidate := Candidate{Window: window}
		if window.SatelliteID != req.SatelliteID || window.StationID != req.StationID {
			candidate.Reason = "endpoint mismatch"
			out = append(out, candidate)
			continue
		}
		station, ok := stations[window.StationID]
		if !ok {
			candidate.Reason = "station unavailable"
			out = append(out, candidate)
			continue
		}
		candidate.Score = req.Priority*100 + window.Capacity
		if req.RequiredCapability != "" {
			matched := false
			for _, cap := range station.Capabilities {
				if strings.EqualFold(cap, req.RequiredCapability) {
					matched = true
					break
				}
			}
			if !matched {
				candidate.Reason = "required capability unavailable"
				out = append(out, candidate)
				continue
			}
		}
		candidate.Allowed = true
		candidate.Reason = "compatible pass window"
		out = append(out, candidate)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Allowed != out[j].Allowed {
			return out[i].Allowed
		}
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Window.Start.Before(out[j].Window.Start)
	})
	return out
}

// Choose returns the highest-ranked compatible window.
func Choose(req domain.ObservationRequest, windows []domain.Window, stations map[string]domain.GroundStation) (Allocation, error) {
	if err := req.Validate(); err != nil {
		return Allocation{}, err
	}
	for _, candidate := range RankCandidates(req, windows, stations) {
		if candidate.Allowed {
			return Allocation{RequestID: req.ID, WindowID: candidate.Window.ID, SatelliteID: req.SatelliteID, StationID: req.StationID, Score: candidate.Score, Reason: candidate.Reason, DecidedAt: time.Now().UTC()}, nil
		}
	}
	return Allocation{}, fmt.Errorf("no compatible window for request %s", req.ID)
}
