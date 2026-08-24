package service

import (
	"fmt"
	"orbitrelay/domain"
	"orbitrelay/event"
	"sort"
	"strings"
	"time"
)

// TelemetryInput is the transport-neutral request used by HTTP and CLI.
type TelemetryInput struct {
	ID, SatelliteID, StationID, PlanID string
	Sequence                           uint64
	CapturedAt                         time.Time
	Values                             map[string]float64
	Flags                              []string
}

// IngestTelemetry validates, normalizes, persists and projects one frame.
func (s *Service) IngestTelemetry(input TelemetryInput) (domain.TelemetryFrame, error) {
	frame := domain.TelemetryFrame{ID: strings.TrimSpace(input.ID), SatelliteID: strings.TrimSpace(input.SatelliteID), StationID: strings.TrimSpace(input.StationID), PlanID: strings.TrimSpace(input.PlanID), Sequence: input.Sequence, CapturedAt: input.CapturedAt, Values: input.Values, Flags: input.Flags}.Normalize()
	if frame.CapturedAt.IsZero() {
		frame.CapturedAt = s.now()
	}
	if err := frame.Validate(); err != nil {
		return domain.TelemetryFrame{}, err
	}
	s.mu.RLock()
	for _, existing := range s.Telemetry[frame.SatelliteID] {
		if existing.ID == frame.ID || existing.Sequence == frame.Sequence {
			s.mu.RUnlock()
			return existing, nil
		}
	}
	s.mu.RUnlock()
	if _, err := s.appendEvent(event.Envelope{AggregateID: frame.SatelliteID, Type: event.TelemetryReceived, Payload: frame, OccurredAt: frame.CapturedAt}); err != nil {
		return domain.TelemetryFrame{}, err
	}
	s.mu.Lock()
	if s.Telemetry == nil {
		s.Telemetry = map[string][]domain.TelemetryFrame{}
	}
	s.Telemetry[frame.SatelliteID] = append(s.Telemetry[frame.SatelliteID], frame)
	sort.SliceStable(s.Telemetry[frame.SatelliteID], func(i, j int) bool {
		return s.Telemetry[frame.SatelliteID][i].Sequence < s.Telemetry[frame.SatelliteID][j].Sequence
	})
	s.mu.Unlock()
	return frame, nil
}

// TelemetryFor returns frames in sequence order with optional plan filtering.
func (s *Service) TelemetryFor(satelliteID, planID string, after uint64, limit int) ([]domain.TelemetryFrame, uint64, error) {
	if strings.TrimSpace(satelliteID) == "" {
		return nil, 0, fmt.Errorf("satellite id required")
	}
	s.mu.RLock()
	frames := append([]domain.TelemetryFrame(nil), s.Telemetry[satelliteID]...)
	s.mu.RUnlock()
	filtered := make([]domain.TelemetryFrame, 0, len(frames))
	for _, frame := range frames {
		if frame.Sequence <= after || (planID != "" && frame.PlanID != planID) {
			continue
		}
		filtered = append(filtered, frame)
	}
	if limit <= 0 {
		limit = 50
	}
	var next uint64
	if len(filtered) > limit {
		next = filtered[limit].Sequence
		filtered = filtered[:limit]
	}
	return filtered, next, nil
}

// TelemetrySummary computes a restart-safe operator projection.
func (s *Service) TelemetrySummary(satelliteID string) (domain.TelemetrySummary, error) {
	s.mu.RLock()
	frames := append([]domain.TelemetryFrame(nil), s.Telemetry[satelliteID]...)
	s.mu.RUnlock()
	if len(frames) == 0 {
		return domain.TelemetrySummary{}, fmt.Errorf("no telemetry for satellite %s", satelliteID)
	}
	return domain.Summarize(frames), nil
}

// LatestTelemetry returns the newest frame without exposing the backing slice.
func (s *Service) LatestTelemetry(satelliteID string) (domain.TelemetryFrame, error) {
	s.mu.RLock()
	frames := s.Telemetry[satelliteID]
	if len(frames) == 0 {
		s.mu.RUnlock()
		return domain.TelemetryFrame{}, fmt.Errorf("no telemetry for satellite %s", satelliteID)
	}
	frame := frames[len(frames)-1]
	frame.Values = cloneValues(frame.Values)
	frame.Flags = append([]string(nil), frame.Flags...)
	s.mu.RUnlock()
	return frame, nil
}

func cloneValues(in map[string]float64) map[string]float64 {
	out := make(map[string]float64, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func (s *Service) now() time.Time {
	if s.Clock == nil {
		return time.Now().UTC()
	}
	return s.Clock.Now().UTC()
}
