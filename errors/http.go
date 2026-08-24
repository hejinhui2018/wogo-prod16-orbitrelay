package errors

import (
	"encoding/json"
	"net/http"
)

// WriteHTTP serializes a business error.
func WriteHTTP(w http.ResponseWriter, e error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": e.Error()})
}
