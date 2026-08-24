package domain

import (
	"fmt"
	"strings"
	"time"
)

// CommandStatus is the lifecycle of an uplink command batch.
type CommandStatus string

const (
	CommandQueued    CommandStatus = "queued"
	CommandSent      CommandStatus = "sent"
	CommandAcked     CommandStatus = "acked"
	CommandTimedOut  CommandStatus = "timed_out"
	CommandCancelled CommandStatus = "cancelled"
	CommandRejected  CommandStatus = "rejected"
)

// CommandBatch represents work that must be delivered during a pass.
type CommandBatch struct {
	ID, PlanID, SatelliteID, StationID string
	Payload                            []byte
	Status                             CommandStatus
	Attempt                            int
	MaxAttempts                        int
	Failure                            string
	QueuedAt, UpdatedAt                time.Time
	AckCode                            string
}

// Validate enforces limits before a command can enter the durable queue.
func (c CommandBatch) Validate() error {
	if strings.TrimSpace(c.ID) == "" || strings.TrimSpace(c.PlanID) == "" {
		return fmt.Errorf("command identifiers required")
	}
	if strings.TrimSpace(c.SatelliteID) == "" || strings.TrimSpace(c.StationID) == "" {
		return fmt.Errorf("command endpoints required")
	}
	if len(c.Payload) == 0 || len(c.Payload) > 64*1024 {
		return fmt.Errorf("command payload must be between 1 and 65536 bytes")
	}
	if c.MaxAttempts < 1 || c.MaxAttempts > 10 {
		return fmt.Errorf("max attempts must be between 1 and 10")
	}
	if c.Status == "" {
		return fmt.Errorf("command status required")
	}
	return nil
}

// CanCommandTransition reports whether a worker may advance a batch.
func CanCommandTransition(from, to CommandStatus) bool {
	switch from {
	case CommandQueued:
		return to == CommandSent || to == CommandCancelled
	case CommandSent:
		return to == CommandAcked || to == CommandTimedOut || to == CommandCancelled
	case CommandTimedOut:
		return to == CommandQueued || to == CommandCancelled
	case CommandAcked, CommandCancelled, CommandRejected:
		return false
	default:
		return false
	}
}

// Terminal reports whether no more delivery transitions are allowed.
func (c CommandBatch) Terminal() bool {
	return c.Status == CommandAcked || c.Status == CommandCancelled || c.Status == CommandRejected
}
