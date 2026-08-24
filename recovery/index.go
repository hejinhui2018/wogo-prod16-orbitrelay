package recovery

import (
	"encoding/json"
	"orbitrelay/domain"
	"orbitrelay/event"
	"sort"
	"time"
)

// Index is the restart projection used by operational queries.
type Index struct {
	Satellites map[string]domain.Satellite
	Stations   map[string]domain.GroundStation
	Windows    map[string]domain.Window
	Requests   map[string]domain.ObservationRequest
	Commands   map[string]domain.CommandBatch
	Telemetry  map[string][]domain.TelemetryFrame
	PlanEvents map[string][]event.Record
	Executions map[string]serviceExecution
}

// serviceExecution mirrors the persisted execution shape without coupling
// recovery to the service package.
type serviceExecution struct {
	ID, PlanID          string
	Step                int
	Status              string
	Attempts            int
	Failure             string
	QueuedAt, UpdatedAt time.Time
}

// NewIndex allocates all maps so callers can safely accept an empty journal.
func NewIndex() *Index {
	return &Index{Satellites: map[string]domain.Satellite{}, Stations: map[string]domain.GroundStation{}, Windows: map[string]domain.Window{}, Requests: map[string]domain.ObservationRequest{}, Commands: map[string]domain.CommandBatch{}, Telemetry: map[string][]domain.TelemetryFrame{}, PlanEvents: map[string][]event.Record{}, Executions: map[string]serviceExecution{}}
}

// BuildIndex replays non-plan aggregates and retains their event history.
func BuildIndex(records []event.Record) *Index {
	index := NewIndex()
	for _, record := range records {
		index.Apply(record)
	}
	for id := range index.Telemetry {
		sort.SliceStable(index.Telemetry[id], func(i, j int) bool { return index.Telemetry[id][i].Sequence < index.Telemetry[id][j].Sequence })
	}
	return index
}

// Apply consumes one event. Unknown event kinds stay in PlanEvents for audit.
func (i *Index) Apply(record event.Record) {
	if i == nil {
		return
	}
	if i.PlanEvents[record.AggregateID] == nil {
		i.PlanEvents[record.AggregateID] = []event.Record{}
	}
	i.PlanEvents[record.AggregateID] = append(i.PlanEvents[record.AggregateID], record)
	switch record.Type {
	case event.ExecutionQueued, event.ExecutionConfirmed, event.ExecutionTimedOut, event.ExecutionRetried, event.ExecutionCancelled:
		var execution serviceExecution
		if event.As(record, &execution) == nil {
			if _, exists := i.Executions[execution.ID]; !exists {
				i.Executions[execution.ID] = execution
			}
		}
	case event.SatelliteRegistered:
		var satellite domain.Satellite
		if event.As(record, &satellite) == nil {
			i.Satellites[satellite.ID] = satellite
		}
	case event.StationRegistered:
		var station domain.GroundStation
		if event.As(record, &station) == nil {
			i.Stations[station.ID] = station
		}
	case event.WindowRegistered:
		var window domain.Window
		if event.As(record, &window) == nil {
			i.Windows[window.ID] = window
		}
	case event.RequestCreated:
		var request domain.ObservationRequest
		if event.As(record, &request) == nil {
			i.Requests[request.ID] = request
		}
	case event.CommandQueued, event.CommandSent, event.CommandAcked, event.CommandTimedOut, event.CommandRetried, event.CommandCancelled:
		var command domain.CommandBatch
		if event.As(record, &command) == nil {
			i.Commands[command.ID] = command
		}
	case event.TelemetryReceived:
		var frame domain.TelemetryFrame
		if event.As(record, &frame) == nil {
			list := i.Telemetry[frame.SatelliteID]
			found := false
			for _, existing := range list {
				if existing.ID == frame.ID {
					found = true
					break
				}
			}
			if !found {
				i.Telemetry[frame.SatelliteID] = append(list, frame)
			}
		}
	}
}

// EncodeIndex is used by diagnostics to make a stable JSON recovery report.
func EncodeIndex(i *Index) ([]byte, error) { return json.Marshal(i) }
