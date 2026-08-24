package http

import (
	"encoding/json"
	"net/http"
	"orbitrelay/errors"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, e error) { errors.WriteHTTP(w, e) }
func decode(r *http.Request, v any) error     { return json.NewDecoder(r.Body).Decode(v) }
