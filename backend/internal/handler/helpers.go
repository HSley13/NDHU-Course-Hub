// Package handler provides HTTP handlers organized by domain.
// This file has shared helper functions used across all handlers.
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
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

// escapeLike escapes LIKE/ILIKE wildcards so user input matches literally.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// PostgreSQL SQLSTATE codes we map to HTTP statuses.
// Full list: https://www.postgresql.org/docs/current/errcodes-appendix.html
const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

// pgErrorCode returns the SQLSTATE of a PostgreSQL error, or "" if err
// is not one. errors.As unwraps pgx's wrapping to reach *pgconn.PgError.
func pgErrorCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

// ruleViolation returns the message of an error raised by one of the
// schema's rule triggers (SQLSTATE 23514 with a HINT naming the rule), so
// handlers can pass the database's explanation on to the user.
func ruleViolation(err error) (string, bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23514" && pgErr.Hint != "" {
		return pgErr.Message, true
	}
	return "", false
}

// isUniqueViolation reports whether err is a UNIQUE constraint failure
// (e.g. a second review of the same course by the same user).
func isUniqueViolation(err error) bool {
	return pgErrorCode(err) == pgUniqueViolation
}

// isForeignKeyViolation reports whether err is a FOREIGN KEY failure
// (e.g. enrolling in a program_id that doesn't exist).
func isForeignKeyViolation(err error) bool {
	return pgErrorCode(err) == pgForeignKeyViolation
}

// targetExists checks that a polymorphic target (vote/report) points at a
// live row. The schema can't enforce this with a FK because target_id may
// reference different tables, so integrity is enforced here instead
// (see docs/normalization_analysis.md).
func targetExists(ctx context.Context, db *pgxpool.Pool, targetType string, targetID int) (bool, error) {
	var query string
	switch targetType {
	case "post":
		query = `SELECT EXISTS (SELECT 1 FROM post WHERE post_id = $1 AND is_deleted = false)`
	case "comment":
		query = `SELECT EXISTS (SELECT 1 FROM comment WHERE comment_id = $1 AND is_deleted = false)`
	case "review":
		query = `SELECT EXISTS (SELECT 1 FROM course_review WHERE review_id = $1)`
	default:
		return false, nil
	}
	var exists bool
	err := db.QueryRow(ctx, query, targetID).Scan(&exists)
	return exists, err
}
