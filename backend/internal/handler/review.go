// Course review handlers — structured ratings and text feedback on courses.
//
// A review is tied to a specific course and user. URLs use the public
// course_code; the table stores course_id (surrogate FK). Each user can
// leave ONE review per course (UNIQUE(user_id, course_id) in the schema).
//
// Fields:
//   - rating: 1–5 integer scale
//   - difficulty: 1–5 (how hard was the course)
//   - workload: 1–5 (how much work outside class)
//   - body: free-text review (optional)
//   - is_anonymous: per-review anonymity toggle
//   - semester_taken, grade_received: optional context
package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ReviewHandler holds the DB pool for course review endpoints.
type ReviewHandler struct {
	DB *pgxpool.Pool
}

// reviewSelect is the shared SELECT for reviews, joined to course for the
// code and to user for the author.
const reviewSelect = `SELECT rv.review_id, rv.course_id, c.course_code, rv.user_id,
	u.username, u.display_name, rv.rating, rv.difficulty, rv.workload, rv.body,
	rv.is_anonymous, rv.semester_taken, rv.grade_received, rv.created_at
	FROM course_review rv
	JOIN course c ON c.course_id = rv.course_id
	JOIN "user" u ON u.user_id = rv.user_id`

// scanReview scans a reviewSelect row and applies anonymity for viewerID.
func scanReview(row pgx.Row, viewerID int) (model.CourseReview, error) {
	var rv model.CourseReview
	var author model.Author
	err := row.Scan(
		&rv.ReviewID, &rv.CourseID, &rv.CourseCode, &rv.UserID,
		&author.Username, &author.DisplayName, &rv.Rating, &rv.Difficulty, &rv.Workload, &rv.Body,
		&rv.IsAnonymous, &rv.SemesterTaken, &rv.GradeReceived, &rv.CreatedAt,
	)
	if err != nil {
		return rv, err
	}
	author.UserID = rv.UserID
	if !rv.IsAnonymous {
		rv.Author = &author
	}
	rv.IsMine = viewerID != 0 && rv.UserID == viewerID
	return rv, nil
}

// reviewInput is the shared request body for create and update.
// Pointers distinguish "not provided" from zero values on update.
type reviewInput struct {
	Rating        *int    `json:"rating"`
	Difficulty    *int    `json:"difficulty"`
	Workload      *int    `json:"workload"`
	Body          *string `json:"body"`
	IsAnonymous   *bool   `json:"is_anonymous"`
	SemesterTaken *string `json:"semester_taken"`
	GradeReceived *string `json:"grade_received"`
}

// validate checks rating bounds and field lengths; requireRatings is true
// on create, where all three ratings must be present.
func (in reviewInput) validate(requireRatings bool) string {
	for _, f := range []struct {
		name  string
		value *int
	}{{"rating", in.Rating}, {"difficulty", in.Difficulty}, {"workload", in.Workload}} {
		if f.value == nil {
			if requireRatings {
				return f.name + " is required"
			}
			continue
		}
		if *f.value < 1 || *f.value > 5 {
			return f.name + " must be between 1 and 5"
		}
	}
	if in.Body != nil && len(*in.Body) > maxBodyLen {
		return "body is too long"
	}
	if in.SemesterTaken != nil && len(*in.SemesterTaken) > 20 {
		return "semester_taken must be at most 20 characters"
	}
	if in.GradeReceived != nil && len(*in.GradeReceived) > 5 {
		return "grade_received must be at most 5 characters"
	}
	return ""
}

// ListReviews returns reviews for a course plus their average ratings.
// GET /api/v1/courses/{code}/reviews
//
// Response: {"summary": {"review_count": 3, "avg_rating": 4.3, ...}, "reviews": [...]}
func (h *ReviewHandler) ListReviews(w http.ResponseWriter, r *http.Request) {
	viewerID := middleware.GetUserID(r.Context())
	courseCode := strings.ToUpper(chi.URLParam(r, "code"))

	var courseID int
	if err := h.DB.QueryRow(r.Context(),
		`SELECT course_id FROM course WHERE course_code = $1`, courseCode,
	).Scan(&courseID); err != nil {
		respondError(w, http.StatusNotFound, "course not found")
		return
	}

	var summary model.ReviewSummary
	if err := h.DB.QueryRow(r.Context(),
		`SELECT COUNT(*), AVG(rating)::float8, AVG(difficulty)::float8, AVG(workload)::float8
		 FROM course_review WHERE course_id = $1`,
		courseID,
	).Scan(&summary.ReviewCount, &summary.AvgRating, &summary.AvgDifficulty, &summary.AvgWorkload); err != nil {
		log.Printf("ERROR summarizing reviews: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch reviews")
		return
	}

	rows, err := h.DB.Query(
		r.Context(),
		reviewSelect+` WHERE rv.course_id = $1 ORDER BY rv.created_at DESC`,
		courseID,
	)
	if err != nil {
		log.Printf("ERROR listing reviews: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch reviews")
		return
	}
	defer rows.Close()

	reviews := []model.CourseReview{}
	for rows.Next() {
		rv, err := scanReview(rows, viewerID)
		if err != nil {
			log.Printf("ERROR scanning review: %v", err)
			continue
		}
		reviews = append(reviews, rv)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"summary": summary,
		"reviews": reviews,
	})
}

// respondReview re-reads a review through reviewSelect so write responses
// match the GET shape.
func (h *ReviewHandler) respondReview(w http.ResponseWriter, r *http.Request, status, reviewID, viewerID int) {
	rv, err := scanReview(h.DB.QueryRow(r.Context(),
		reviewSelect+` WHERE rv.review_id = $1`, reviewID,
	), viewerID)
	if err != nil {
		log.Printf("ERROR re-reading review %d: %v", reviewID, err)
		respondError(w, http.StatusInternalServerError, "failed to load review")
		return
	}
	respondJSON(w, status, rv)
}

// CreateReview adds a review for a course.
// POST /api/v1/courses/{code}/reviews
// Body: {"rating": 4, "difficulty": 3, "workload": 2, "body": "...", "is_anonymous": false,
//
//	"semester_taken": "113-1", "grade_received": "A"}
func (h *ReviewHandler) CreateReview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	courseCode := strings.ToUpper(chi.URLParam(r, "code"))

	var req reviewInput
	if !decodeJSON(w, r, &req) {
		return
	}
	if msg := req.validate(true); msg != "" {
		respondError(w, http.StatusBadRequest, msg)
		return
	}
	isAnonymous := req.IsAnonymous != nil && *req.IsAnonymous

	// INSERT ... SELECT resolves course_code to course_id in one statement;
	// zero rows inserted means the course doesn't exist.
	var reviewID int
	err := h.DB.QueryRow(
		r.Context(),
		`INSERT INTO course_review
		    (course_id, user_id, rating, difficulty, workload, body,
		     is_anonymous, semester_taken, grade_received)
		 SELECT course_id, $2, $3, $4, $5, $6, $7, $8, $9
		 FROM course WHERE course_code = $1
		 RETURNING review_id`,
		courseCode, userID, *req.Rating, *req.Difficulty, *req.Workload, req.Body,
		isAnonymous, req.SemesterTaken, req.GradeReceived,
	).Scan(&reviewID)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "course not found")
		return
	}
	if err != nil {
		if isUniqueViolation(err) {
			respondError(w, http.StatusConflict, "you already reviewed this course")
			return
		}
		log.Printf("ERROR creating review: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create review")
		return
	}

	h.respondReview(w, r, http.StatusCreated, reviewID, userID)
}

// UpdateReview updates an existing review (only by its author).
// PUT /api/v1/reviews/{id}
func (h *ReviewHandler) UpdateReview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	reviewID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid review ID")
		return
	}

	var req reviewInput
	if !decodeJSON(w, r, &req) {
		return
	}
	if msg := req.validate(false); msg != "" {
		respondError(w, http.StatusBadRequest, msg)
		return
	}

	// null leaves a field unchanged; for the optional text fields an empty
	// string clears them, so a grade can be removed after it was given.
	tag, err := h.DB.Exec(
		r.Context(),
		`UPDATE course_review
		 SET rating = COALESCE($1, rating),
		     difficulty = COALESCE($2, difficulty),
		     workload = COALESCE($3, workload),
		     body = CASE WHEN $4::text IS NULL THEN body ELSE NULLIF($4, '') END,
		     is_anonymous = COALESCE($5, is_anonymous),
		     semester_taken = CASE WHEN $6::varchar IS NULL THEN semester_taken ELSE NULLIF($6, '') END,
		     grade_received = CASE WHEN $7::varchar IS NULL THEN grade_received ELSE NULLIF($7, '') END
		 WHERE review_id = $8 AND user_id = $9`,
		req.Rating, req.Difficulty, req.Workload, req.Body, req.IsAnonymous,
		req.SemesterTaken, req.GradeReceived, reviewID, userID,
	)
	if err != nil {
		log.Printf("ERROR updating review: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to update review")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "review not found or not yours")
		return
	}

	h.respondReview(w, r, http.StatusOK, reviewID, userID)
}

// DeleteReview hard-deletes a review (only by its author).
// DELETE /api/v1/reviews/{id}
func (h *ReviewHandler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	reviewID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid review ID")
		return
	}

	tag, err := h.DB.Exec(
		r.Context(),
		`DELETE FROM course_review WHERE review_id = $1 AND user_id = $2`,
		reviewID, userID,
	)
	if err != nil {
		log.Printf("ERROR deleting review: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete review")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "review not found or not yours")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "review deleted"})
}
