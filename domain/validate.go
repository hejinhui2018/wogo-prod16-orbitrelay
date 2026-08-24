package domain

import "fmt"

// Validate checks required identifiers and interval consistency.
func (w Window) Validate() error {
	if w.ID == "" || w.SatelliteID == "" || w.StationID == "" {
		return fmt.Errorf("window identifiers required")
	}
	if !w.Start.Before(w.End) {
		return fmt.Errorf("window end must follow start")
	}
	return nil
}

// Validate checks an observation request.
func (r ObservationRequest) Validate() error {
	if r.ID == "" || r.SatelliteID == "" || r.StationID == "" || r.WindowID == "" {
		return fmt.Errorf("request identifiers required")
	}
	return nil
}
