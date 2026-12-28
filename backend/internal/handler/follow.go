// Course follows and the personal feed.
//
// course_follow is an M:N table keyed by (user_id, course_id). Like
// bookmarks, following uses PUT so repeating it is harmless.
package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FollowHandler holds the DB pool for follow and feed endpoints.
type FollowHandler struct {
	DB *pgxpool.Pool
}

// courseIDByCode resolves a public course code, writing a 404/500 on failure.
func (h *FollowHandler) courseIDByCode(w http.ResponseWriter, r *http.Request) (int, bool) {
	var id int
	err := h.DB.QueryRow(r.Context(), `SELECT course_id FROM course WHERE course_code = $1`,
		strings.ToUpper(chi.URLParam(r, "code"))).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "course not found")
		return 0, false
	}
	if err != nil {
		log.Printf("ERROR looking up course: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to look up course")
		return 0, false
	}
	return id, true
}

// FollowCourse follows a course.
// PUT /api/v1/courses/{code}/follow
func (h *FollowHandler) FollowCourse(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	courseID, ok := h.courseIDByCode(w, r)
	if !ok {
		return
	}

	tag, err := h.DB.Exec(r.Context(),
		`INSERT INTO course_follow (user_id, course_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, courseID)
	if err != nil {
		log.Printf("ERROR following course: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to follow course")
		return
	}

	status := http.StatusOK // already following
	if tag.RowsAffected() == 1 {
		status = http.StatusCreated
	}
	respondJSON(w, status, map[string]interface{}{"course_id": courseID, "is_following": true})
}

// UnfollowCourse stops following a course.
// DELETE /api/v1/courses/{code}/follow
func (h *FollowHandler) UnfollowCourse(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	courseID, ok := h.courseIDByCode(w, r)
	if !ok {
		return
	}

	tag, err := h.DB.Exec(r.Context(),
		`DELETE FROM course_follow WHERE user_id = $1 AND course_id = $2`, userID, courseID)
	if err != nil {
		log.Printf("ERROR unfollowing course: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to unfollow course")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "not following this course")
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"course_id": courseID, "is_following": false})
}

// ListFollows returns the courses the current user follows, in curriculum order.
// GET /api/v1/follows
func (h *FollowHandler) ListFollows(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	courses, err := queryCourses(r.Context(), h.DB,
		`SELECT `+courseColumns+`
		 FROM course_follow f
		 JOIN course c ON c.course_id = f.course_id
		 WHERE f.user_id = $1`+courseOrder,
		userID)
	if err != nil {
		log.Printf("ERROR listing follows: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch followed courses")
		return
	}
	respondJSON(w, http.StatusOK, courses)
}
