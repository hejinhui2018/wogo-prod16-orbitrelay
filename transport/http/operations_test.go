package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"orbitrelay/service"
	"orbitrelay/store"
	"testing"
)

func TestOperationalRoutesUseDurableService(t *testing.T) {
	st, records, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.New(st, records)
	if err := svc.CreatePlan("plan-http", "request-http"); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer((&Server{Svc: svc, Store: st}).Handler())
	defer server.Close()

	telemetry := map[string]any{"id": "frame-http", "station_id": "gs", "plan_id": "plan-http", "sequence": 1, "captured_at": "2026-01-01T00:00:00Z", "values": map[string]float64{"signal": 9}}
	body, _ := json.Marshal(telemetry)
	response, err := http.Post(server.URL+"/telemetry/sat-http", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("telemetry status %d", response.StatusCode)
	}
	response.Body.Close()
	response, err = http.Get(server.URL + "/telemetry/sat-http/summary")
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("summary status %d", response.StatusCode)
	}
	response.Body.Close()

	command := service.CommandInput{ID: "cmd-http", PlanID: "plan-http", SatelliteID: "sat-http", StationID: "gs", Payload: []byte("PING"), MaxAttempts: 2}
	body, _ = json.Marshal(command)
	response, err = http.Post(server.URL+"/commands/cmd-http", "application/json", bytes.NewReader(body))
	if err != nil || response.StatusCode != http.StatusCreated {
		t.Fatalf("command create: %v status=%d", err, response.StatusCode)
	}
	response.Body.Close()
	response, err = http.Post(server.URL+"/commands/cmd-http/send", "application/json", bytes.NewReader([]byte("{}")))
	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("command send: %v status=%d", err, response.StatusCode)
	}
	response.Body.Close()
}
