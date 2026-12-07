// Package httpx holds small HTTP helpers shared by every handler, so
// responses and security behavior stay consistent across the API.
package httpx

import (
	"encoding/json"
	"net/http"
)

// WriteJSON writes v as a JSON response. Using this everywhere (instead of
// http.Error, which writes text/plain) keeps every response body JSON,
// which is what a JSON API's clients expect and what CORS/Content-Type
// checks below assume.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteJSONError writes {"error": message} with the given status code.
func WriteJSONError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{"error": message})
}
