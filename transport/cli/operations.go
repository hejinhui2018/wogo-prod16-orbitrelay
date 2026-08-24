package cli

import (
	"encoding/json"
	"fmt"
	"orbitrelay/service"
	"os"
	"strconv"
)

// RunOperational handles read-only commands used during restart checks.
func RunOperational(args []string, svc *service.Service) error {
	if len(args) == 0 || svc == nil {
		return fmt.Errorf("operational command requires service")
	}
	switch args[0] {
	case "integrity":
		report, err := svc.CheckIntegrity()
		if err != nil {
			return err
		}
		return printJSON(report)
	case "reconcile":
		return printJSON(svc.Reconcile())
	case "events":
		if len(args) < 2 {
			return fmt.Errorf("events requires plan id")
		}
		records, err := svc.EventForPlan(args[1])
		if err != nil {
			return err
		}
		return printJSON(records)
	case "telemetry-summary":
		if len(args) < 2 {
			return fmt.Errorf("telemetry-summary requires satellite id")
		}
		summary, err := svc.TelemetrySummary(args[1])
		if err != nil {
			return err
		}
		return printJSON(summary)
	case "telemetry":
		if len(args) < 2 {
			return fmt.Errorf("telemetry requires satellite id")
		}
		after := uint64(0)
		if len(args) >= 3 {
			parsed, err := strconv.ParseUint(args[2], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid cursor: %w", err)
			}
			after = parsed
		}
		frames, next, err := svc.TelemetryFor(args[1], "", after, 50)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"frames": frames, "next": next})
	default:
		return fmt.Errorf("unknown operational command %s", args[0])
	}
}

func printJSON(value any) error {
	encoder := json.NewEncoder(stdout())
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func stdout() *os.File { return os.Stdout }
