package http

import (
	"net/http"
	"orbitrelay/service"
	"strconv"
	"strings"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, methodError(r.Method))
		return
	}
	status, err := s.Svc.DurableHealth()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, methodError(r.Method))
		return
	}
	writeJSON(w, http.StatusOK, s.Svc.MetricsSnapshot())
}

func (s *Server) integrity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, methodError(r.Method))
		return
	}
	report, err := s.Svc.CheckIntegrity()
	if err != nil {
		writeErr(w, err)
		return
	}
	if len(report.Issues) > 0 {
		writeJSON(w, http.StatusConflict, report)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) reconcile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, methodError(r.Method))
		return
	}
	writeJSON(w, http.StatusOK, s.Svc.Reconcile())
}

func (s *Server) telemetry(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/telemetry/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeErr(w, serviceError("satellite id required"))
		return
	}
	satelliteID := parts[0]
	if r.Method == http.MethodPost && len(parts) == 1 {
		var input service.TelemetryInput
		if err := decode(r, &input); err != nil {
			writeErr(w, err)
			return
		}
		if input.SatelliteID == "" {
			input.SatelliteID = satelliteID
		}
		frame, err := s.Svc.IngestTelemetry(input)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, frame)
		return
	}
	if r.Method != http.MethodGet {
		writeErr(w, methodError(r.Method))
		return
	}
	if len(parts) == 2 && parts[1] == "summary" {
		summary, err := s.Svc.TelemetrySummary(satelliteID)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, summary)
		return
	}
	after, _ := strconv.ParseUint(r.URL.Query().Get("after"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	frames, next, err := s.Svc.TelemetryFor(satelliteID, r.URL.Query().Get("plan_id"), after, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"frames": frames, "next": next})
}

func (s *Server) commands(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/commands/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeErr(w, serviceError("command id required"))
		return
	}
	if r.Method == http.MethodPost && len(parts) == 1 {
		var input service.CommandInput
		if err := decode(r, &input); err != nil {
			writeErr(w, err)
			return
		}
		if input.ID == "" {
			input.ID = parts[0]
		}
		command, err := s.Svc.QueueCommand(input)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, command)
		return
	}
	if r.Method == http.MethodGet && len(parts) == 1 {
		command, err := s.Svc.Command(parts[0])
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, command)
		return
	}
	if r.Method != http.MethodPost || len(parts) != 2 {
		writeErr(w, methodError(r.Method))
		return
	}
	commandID, action := parts[0], parts[1]
	var (
		command serviceCommand
		err     error
	)
	switch action {
	case "send":
		command.value, err = s.Svc.SendCommand(commandID)
	case "ack":
		var body struct {
			Code string `json:"code"`
		}
		if decodeErr := decode(r, &body); decodeErr != nil {
			err = decodeErr
		} else {
			command.value, err = s.Svc.AcknowledgeCommand(commandID, body.Code)
		}
	case "timeout":
		var body struct {
			Reason string `json:"reason"`
		}
		if decodeErr := decode(r, &body); decodeErr != nil {
			err = decodeErr
		} else {
			command.value, err = s.Svc.TimeoutCommand(commandID, body.Reason)
		}
	case "retry":
		command.value, err = s.Svc.RetryCommand(commandID)
	case "cancel":
		command.value, err = s.Svc.CancelCommand(commandID)
	default:
		err = serviceError("unknown command action")
	}
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, command.value)
}

type serviceCommand struct {
	value any
}

type simpleError string

func (e simpleError) Error() string     { return string(e) }
func serviceError(message string) error { return simpleError(message) }
func methodError(method string) error   { return simpleError("method not allowed: " + method) }
