// User profile handlers — update profile, switch language, deactivate.
//
// All endpoints act on the authenticated user ("me"); there is no way to
// modify another user's account through the API.
package handler

import (
	"log"
	"net/http"
	"strings"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserHandler holds the DB pool for profile endpoints.
type UserHandler struct {
	DB *pgxpool.Pool
}

// UpdateMe edits the current user's profile. Omitted fields are unchanged.
// PUT /api/v1/users/me
// Body: {"display_name": "...", "department_id": "CSIE", "year_of_study": 3}
func (h *UserHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req struct {
		DisplayName  *string `json:"display_name"`
		DepartmentID *string `json:"department_id"`
		YearOfStudy  *int    `json:"year_of_study"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.DisplayName != nil {
		trimmed := strings.TrimSpace(*req.DisplayName)
		if trimmed == "" || len(trimmed) > 100 {
			respondError(w, http.StatusBadRequest, "display_name must be 1 to 100 characters")
			return
		}
		req.DisplayName = &trimmed
	}
	if req.YearOfStudy != nil && (*req.YearOfStudy < 1 || *req.YearOfStudy > 6) {
		respondError(w, http.StatusBadRequest, "year_of_study must be between 1 and 6")
		return
	}

	user, err := scanUser(h.DB.QueryRow(
		r.Context(),
		`UPDATE "user"
		 SET display_name = COALESCE($1, display_name),
		     department_id = COALESCE($2, department_id),
		     year_of_study = COALESCE($3, year_of_study)
		 WHERE user_id = $4 AND is_active = true
		 RETURNING `+userColumns,
		req.DisplayName, req.DepartmentID, req.YearOfStudy, userID,
	))
	if err != nil {
		if isForeignKeyViolation(err) {
			respondError(w, http.StatusBadRequest, "unknown department_id")
			return
		}
		respondError(w, http.StatusNotFound, "user not found")
		return
	}

	respondJSON(w, http.StatusOK, user)
}

// UpdateLanguage switches the current user's preferred UI language.
// PUT /api/v1/users/me/language
// Body: {"language": "zh"}
func (h *UserHandler) UpdateLanguage(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req struct {
		Language string `json:"language"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Language != "en" && req.Language != "zh" {
		respondError(w, http.StatusBadRequest, "language must be en or zh")
		return
	}

	user, err := scanUser(h.DB.QueryRow(
		r.Context(),
		`UPDATE "user" SET preferred_language = $1
		 WHERE user_id = $2 AND is_active = true
		 RETURNING `+userColumns,
		req.Language, userID,
	))
	if err != nil {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}

	respondJSON(w, http.StatusOK, user)
}

// DeactivateMe soft-deactivates the current account and logs it out.
// DELETE /api/v1/users/me
//
// The row is kept (is_active = false) so posts and moderation history stay
// intact; login and "me" both filter on is_active.
func (h *UserHandler) DeactivateMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	tag, err := h.DB.Exec(
		r.Context(),
		`UPDATE "user" SET is_active = false WHERE user_id = $1 AND is_active = true`,
		userID,
	)
	if err != nil {
		log.Printf("ERROR deactivating user: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to deactivate account")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}

	middleware.ClearTokenCookie(w)
	respondJSON(w, http.StatusOK, map[string]string{"message": "account deactivated"})
}
