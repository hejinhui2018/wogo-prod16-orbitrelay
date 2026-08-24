package domain

import "time"

// Satellite is an observable spacecraft.
type Satellite struct {
	ID, Name  string
	NORAD     int
	CreatedAt time.Time
}

// GroundStation is a receiving/transmitting site.
type GroundStation struct {
	ID, Name, Location string
	Capabilities       []string
	CreatedAt          time.Time
}

// Window is an available pass interval for a satellite and station.
type Window struct {
	ID, SatelliteID, StationID string
	Start, End                 time.Time
	CreatedAt                  time.Time
	Capacity                   int
}

// ObservationRequest describes requested work.
type ObservationRequest struct {
	ID, SatelliteID, StationID, WindowID, Name string
	Priority                                   int
	CreatedAt                                  time.Time
	RequiredCapability                         string
	IdempotencyKey                             string
}
