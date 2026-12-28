// Course follows and the personal feed.
//
// course_follow is an M:N table keyed by (user_id, course_id). Like
// bookmarks, following uses PUT so repeating it is harmless.
package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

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

// FeedItem is one entry in the personal feed: a new post or review on a
// followed course.
type FeedItem struct {
	Kind         string    `json:"kind"` // "post" or "review"
	ID           int       `json:"id"`   // post_id or review_id
	CourseCode   string    `json:"course_code"`
	CourseNameEN string    `json:"course_name_en"`
	CourseNameZH string    `json:"course_name_zh"`
	Title        string    `json:"title"`  // post title, or the review text excerpt
	Rating       *int      `json:"rating"` // reviews only
	Author       *string   `json:"author"` // display name; null when anonymous
	CreatedAt    time.Time `json:"created_at"`
}

// GetFeed returns recent posts and reviews on the courses the user follows,
// newest first, excluding the user's own content.
// GET /api/v1/feed?limit=30
//
// One UNION ALL over the two kinds of activity, so ordering and the limit
// apply across both.
func (h *FollowHandler) GetFeed(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 30
	}

	rows, err := h.DB.Query(r.Context(),
		`WITH followed AS (SELECT course_id FROM course_follow WHERE user_id = $1)
		 SELECT kind, id, course_code, name_en, name_zh, title, rating, author, created_at
		 FROM (
		     SELECT 'post' AS kind, p.post_id AS id, c.course_code, c.name_en, c.name_zh,
		            p.title::text AS title, NULL::int AS rating,
		            CASE WHEN p.is_anonymous THEN NULL ELSE u.display_name END AS author,
		            p.created_at
		     FROM post p
		     JOIN followed f ON f.course_id = p.course_id
		     JOIN course c ON c.course_id = p.course_id
		     JOIN "user" u ON u.user_id = p.user_id
		     WHERE p.is_deleted = false AND p.user_id <> $1
		   UNION ALL
		     SELECT 'review', rv.review_id, c.course_code, c.name_en, c.name_zh,
		            COALESCE(left(rv.body, 140), ''), rv.rating,
		            CASE WHEN rv.is_anonymous THEN NULL ELSE u.display_name END,
		            rv.created_at
		     FROM course_review rv
		     JOIN followed f ON f.course_id = rv.course_id
		     JOIN course c ON c.course_id = rv.course_id
		     JOIN "user" u ON u.user_id = rv.user_id
		     WHERE rv.user_id <> $1
		 ) activity
		 ORDER BY created_at DESC
		 LIMIT $2`,
		userID, limit)
	if err != nil {
		log.Printf("ERROR building feed: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch feed")
		return
	}
	defer rows.Close()

	items := []FeedItem{}
	for rows.Next() {
		var it FeedItem
		if err := rows.Scan(&it.Kind, &it.ID, &it.CourseCode, &it.CourseNameEN, &it.CourseNameZH,
			&it.Title, &it.Rating, &it.Author, &it.CreatedAt); err != nil {
			log.Printf("ERROR scanning feed item: %v", err)
			continue
		}
		items = append(items, it)
	}
	respondJSON(w, http.StatusOK, items)
}
