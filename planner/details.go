package planner

import (
	"orbitrelay/domain"
	"sort"
	"time"
)

type ConflictSet struct {
	Conflicts []domain.ConflictDetail
	CheckedAt time.Time
}

func Explain(w domain.Window, requests []domain.ObservationRequest, windows map[string]domain.Window) ConflictSet {
	out := ConflictSet{CheckedAt: time.Now().UTC()}
	for _, r := range requests {
		x, ok := windows[r.WindowID]
		if !ok {
			continue
		}
		if x.SatelliteID == w.SatelliteID && x.StationID == w.StationID && w.Start.Before(x.End) && x.Start.Before(w.End) {
			out.Conflicts = append(out.Conflicts, domain.ConflictDetail{WindowID: x.ID, RequestID: r.ID, SatelliteID: x.SatelliteID, StationID: x.StationID, Start: x.Start, End: x.End, Reason: "overlapping pass window"})
		}
	}
	sort.Slice(out.Conflicts, func(i, j int) bool { return out.Conflicts[i].Start.Before(out.Conflicts[j].Start) })
	return out
}
func Available(windows map[string]domain.Window, q domain.ResourceQuery) []domain.Window {
	out := []domain.Window{}
	for _, w := range windows {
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
	return out
}
