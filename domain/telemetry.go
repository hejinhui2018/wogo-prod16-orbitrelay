package domain

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// TelemetryFrame is a normalized observation received from a satellite.
type TelemetryFrame struct {
	ID, SatelliteID, StationID, PlanID string
	CapturedAt                         time.Time
	Sequence                           uint64
	Values                             map[string]float64
	Flags                              []string
}

// Validate rejects frames that cannot be replayed or correlated to a plan.
func (f TelemetryFrame) Validate() error {
	if strings.TrimSpace(f.ID) == "" || strings.TrimSpace(f.SatelliteID) == "" {
		return fmt.Errorf("telemetry identifiers required")
	}
	if f.CapturedAt.IsZero() || f.Sequence == 0 {
		return fmt.Errorf("telemetry timestamp and sequence required")
	}
	if len(f.Values) == 0 {
		return fmt.Errorf("telemetry values required")
	}
	for name, value := range f.Values {
		if strings.TrimSpace(name) == "" || math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("telemetry value %q is not finite", name)
		}
	}
	return nil
}

// Normalize returns a copy with stable keys and sorted flags for persistence.
func (f TelemetryFrame) Normalize() TelemetryFrame {
	out := f
	out.Values = make(map[string]float64, len(f.Values))
	for k, v := range f.Values {
		out.Values[strings.ToLower(strings.TrimSpace(k))] = v
	}
	out.Flags = append([]string(nil), f.Flags...)
	sort.Strings(out.Flags)
	return out
}

// TelemetrySummary is the projection used by operators and the HTTP API.
type TelemetrySummary struct {
	SatelliteID string             `json:"satellite_id"`
	Frames      int                `json:"frames"`
	First       time.Time          `json:"first"`
	Last        time.Time          `json:"last"`
	LastSeq     uint64             `json:"last_sequence"`
	Averages    map[string]float64 `json:"averages"`
	Flags       []string           `json:"flags"`
}

// Summarize computes a deterministic projection from ordered frames.
func Summarize(frames []TelemetryFrame) TelemetrySummary {
	if len(frames) == 0 {
		return TelemetrySummary{Averages: map[string]float64{}}
	}
	ordered := append([]TelemetryFrame(nil), frames...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].CapturedAt.Before(ordered[j].CapturedAt) })
	sums := map[string]float64{}
	counts := map[string]int{}
	flagSet := map[string]bool{}
	for _, frame := range ordered {
		if frame.CapturedAt.Before(ordered[0].CapturedAt) {
			continue
		}
		for key, value := range frame.Values {
			sums[key] += value
			counts[key]++
		}
		for _, flag := range frame.Flags {
			flagSet[flag] = true
		}
	}
	averages := make(map[string]float64, len(sums))
	for key, sum := range sums {
		averages[key] = sum / float64(counts[key])
	}
	flags := make([]string, 0, len(flagSet))
	for flag := range flagSet {
		flags = append(flags, flag)
	}
	sort.Strings(flags)
	return TelemetrySummary{SatelliteID: ordered[0].SatelliteID, Frames: len(ordered), First: ordered[0].CapturedAt, Last: ordered[len(ordered)-1].CapturedAt, LastSeq: ordered[len(ordered)-1].Sequence, Averages: averages, Flags: flags}
}
