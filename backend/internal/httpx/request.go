package httpx

import (
	"encoding/json"
	"net/http"
)

// maxBodyBytes caps JSON request bodies: forms are a few hundred bytes.
const maxBodyBytes = 64 << 10

// DecodeJSON reads r's body into v, rejecting unknown fields and bodies
// over maxBodyBytes. On failure it writes a 400 and returns false.
func DecodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		WriteJSONError(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}
