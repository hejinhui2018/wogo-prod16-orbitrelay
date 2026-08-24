package domain

import (
	"fmt"
	"strings"
	"time"
)

type AntennaCapability struct {
	ID, StationID, Name string
	Bands               []string
	MaxConcurrent       int
	Enabled             bool
	CreatedAt           time.Time
}

func (a AntennaCapability) Validate() error {
	if a.ID == "" || a.StationID == "" || a.Name == "" {
		return fmt.Errorf("capability identifiers required")
	}
	if a.MaxConcurrent < 1 {
		return fmt.Errorf("capacity must be positive")
	}
	return nil
}
func (a AntennaCapability) Supports(required string) bool {
	if required == "" {
		return true
	}
	for _, b := range a.Bands {
		if strings.EqualFold(b, required) {
			return a.Enabled
		}
	}
	return false
}

type ConflictDetail struct {
	WindowID, RequestID, SatelliteID, StationID string
	Start, End                                  time.Time
	Reason                                      string
}

func (c ConflictDetail) Error() string {
	return fmt.Sprintf("%s: window %s request %s", c.Reason, c.WindowID, c.RequestID)
}

type ResourceQuery struct {
	SatelliteID, StationID string
	From, To               time.Time
	Capability             string
}

func (q ResourceQuery) Valid() error {
	if !q.From.Before(q.To) {
		return fmt.Errorf("query interval invalid")
	}
	return nil
}
