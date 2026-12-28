// Course review handlers — structured ratings and text feedback on courses.
//
// A review is tied to a specific course (by course_code) and user.
// Each user can leave ONE review per course (enforced by a composite
// unique constraint on (user_id, course_code) in the schema).
//
// Fields:
//   - rating: 1–5 integer scale
//   - difficulty: 1–5 (how hard was the course)
//   - workload: 1–5 (how much work outside class)
//   - body: free-text review (optional)
//   - is_anonymous: per-review anonymity toggle
package handler

import (
	"context"
	"log"
	"net/http"
	"strconv"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ReviewHandler holds the DB pool for course review endpoints.
type ReviewHandler struct {
	DB *pgxpool.Pool
}

// ListReviews returns reviews for a specific course.
// GET /api/v1/courses/{code}/reviews
func (h *ReviewHandler) ListReviews(w http.ResponseWriter, r *http.Request) {
	courseCode := chi.URLParam(r, "code")

	rows, err := h.DB.Query(
		context.Background(),
		`SELECT review_id, user_id, course_code, rating, difficulty,
		        workload, body, is_anonymous, created_at, updated_at
		 FROM course_review
		 WHERE course_code = $1
		 ORDER BY created_at DESC`,
		courseCode,
	)
	if err != nil {
		log.Printf("ERROR listing reviews: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch reviews")
		return
	}
	defer rows.Close()

	var reviews []model.CourseReview
	for rows.Next() {
		var rv model.CourseReview
		if err := rows.Scan(
			&rv.ReviewID, &rv.UserID, &rv.CourseCode, &rv.Rating, &rv.Difficulty,
			&rv.Workload, &rv.Body, &rv.IsAnonymous, &rv.CreatedAt, &rv.UpdatedAt,
		); err != nil {
			log.Printf("ERROR scanning review: %v", err)
			continue
		}
		if rv.IsAnonymous {
			rv.UserID = 0
		}
		reviews = append(reviews, rv)
	}

	respondJSON(w, http.StatusOK, reviews)
}

// CreateReview adds a review for a course.
// POST /api/v1/courses/{code}/reviews
// Body: {"rating": 4, "difficulty": 3, "workload": 2, "body": "...", "is_anonymous": false}
func (h *ReviewHandler) CreateReview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	courseCode := chi.URLParam(r, "code")

	var req struct {
		Rating      int    `json:"rating"`
		Difficulty  int    `json:"difficulty"`
		Workload    int    `json:"workload"`
		Body        string `json:"body"`
		IsAnonymous bool   `json:"is_anonymous"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	// Validate rating bounds (1-5)
	if req.Rating < 1 || req.Rating > 5 {
		respondError(w, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}
	if req.Difficulty < 1 || req.Difficulty > 5 {
		respondError(w, http.StatusBadRequest, "difficulty must be between 1 and 5")
		return
	}
	if req.Workload < 1 || req.Workload > 5 {
		respondError(w, http.StatusBadRequest, "workload must be between 1 and 5")
		return
	}

	var rv model.CourseReview
	err := h.DB.QueryRow(
		context.Background(),
		`INSERT INTO course_review (user_id, course_code, rating, difficulty, workload, body, is_anonymous)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING review_id, user_id, course_code, rating, difficulty,
		           workload, body, is_anonymous, created_at, updated_at`,
		userID, courseCode, req.Rating, req.Difficulty, req.Workload, req.Body, req.IsAnonymous,
	).Scan(
		&rv.ReviewID, &rv.UserID, &rv.CourseCode, &rv.Rating, &rv.Difficulty,
		&rv.Workload, &rv.Body, &rv.IsAnonymous, &rv.CreatedAt, &rv.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			respondError(w, http.StatusConflict, "you already reviewed this course")
			return
		}
		log.Printf("ERROR creating review: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create review")
		return
	}

	if rv.IsAnonymous {
		rv.UserID = 0
	}

	respondJSON(w, http.StatusCreated, rv)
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

	var req struct {
		Rating     *int    `json:"rating"`
		Difficulty *int    `json:"difficulty"`
		Workload   *int    `json:"workload"`
		Body       *string `json:"body"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	// Validate any provided rating bounds
	if req.Rating != nil && (*req.Rating < 1 || *req.Rating > 5) {
		respondError(w, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}
	if req.Difficulty != nil && (*req.Difficulty < 1 || *req.Difficulty > 5) {
		respondError(w, http.StatusBadRequest, "difficulty must be between 1 and 5")
		return
	}
	if req.Workload != nil && (*req.Workload < 1 || *req.Workload > 5) {
		respondError(w, http.StatusBadRequest, "workload must be between 1 and 5")
		return
	}

	var rv model.CourseReview
	err = h.DB.QueryRow(
		context.Background(),
		`UPDATE course_review
		 SET rating = COALESCE($1, rating),
		     difficulty = COALESCE($2, difficulty),
		     workload = COALESCE($3, workload),
		     body = COALESCE($4, body),
		     updated_at = NOW()
		 WHERE review_id = $5 AND user_id = $6
		 RETURNING review_id, user_id, course_code, rating, difficulty,
		           workload, body, is_anonymous, created_at, updated_at`,
		req.Rating, req.Difficulty, req.Workload, req.Body, reviewID, userID,
	).Scan(
		&rv.ReviewID, &rv.UserID, &rv.CourseCode, &rv.Rating, &rv.Difficulty,
		&rv.Workload, &rv.Body, &rv.IsAnonymous, &rv.CreatedAt, &rv.UpdatedAt,
	)
	if err != nil {
		respondError(w, http.StatusNotFound, "review not found or not yours")
		return
	}

	respondJSON(w, http.StatusOK, rv)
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
		context.Background(),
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
