// Package handler provides HTTP handlers organized by domain.
// This file has shared helper functions used across all handlers.
package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// respondJSON writes a JSON response with the given status code.
// Every API response goes through this — it sets Content-Type
// and handles serialization errors gracefully.
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Printf("ERROR encoding JSON response: %v", err)
		}
	}
}

// respondError writes a JSON error response.
// Use this for all error responses to keep the format consistent:
//
//	{"error": "something went wrong"}
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// decodeJSON reads and parses a JSON request body into dst.
// Returns false if parsing fails (and writes the 400 error response).
// Handlers can call this and bail out early on false:
//
//	var req model.RegisterRequest
//	if !decodeJSON(w, r, &req) {
//	    return
//	}
func decodeJSON(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

// itoa converts an int to a string — shorthand for strconv.Itoa
// used when building dynamic SQL parameter placeholders like $1, $2.
func itoa(n int) string {
	return strconv.Itoa(n)
}
