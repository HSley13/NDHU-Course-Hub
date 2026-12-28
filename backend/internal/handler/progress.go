// Academic progress handlers — enrollment and course completion tracking.
//
// This is the core "academic tracker" feature:
//   1. Student enrolls in a program (e.g., CSIE Fundamental)
//   2. Student marks courses as completed / in_progress / planned
//   3. Progress endpoint computes credits earned vs total — NEVER stored
//
// Why compute progress at query time instead of storing it?
//   - Avoids update anomalies: if a course's credits change or a completion
//     is deleted, we'd have to find and update every affected enrollment's
//     progress. Computing fresh each time is simpler and always correct.
package handler

import (
	"context"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ProgressHandler holds the DB pool for enrollment and completion endpoints.
type ProgressHandler struct {
	DB *pgxpool.Pool
}

// ==========================================
// ENROLLMENTS — which programs is the student in?
// ==========================================

// ListEnrollments returns all program enrollments for the authenticated user.
// GET /api/v1/enrollments
func (h *ProgressHandler) ListEnrollments(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	rows, err := h.DB.Query(
		context.Background(),
		`SELECT e.enrollment_id, e.user_id, e.program_id, e.enrolled_at, e.is_active,
		        p.name_en, p.name_zh, p.department_id
		 FROM user_enrollment e
		 JOIN program p ON p.program_id = e.program_id
		 WHERE e.user_id = $1
		 ORDER BY e.enrolled_at`,
		userID,
	)
	if err != nil {
		log.Printf("ERROR listing enrollments: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch enrollments")
		return
	}
	defer rows.Close()

	type EnrollmentWithProgram struct {
		model.UserEnrollment
		ProgramNameEN string `json:"program_name_en"`
		ProgramNameZH string `json:"program_name_zh"`
		DepartmentID  string `json:"department_id"`
	}

	var results []EnrollmentWithProgram
	for rows.Next() {
		var e EnrollmentWithProgram
		if err := rows.Scan(
			&e.EnrollmentID, &e.UserID, &e.ProgramID, &e.EnrolledAt, &e.IsActive,
			&e.ProgramNameEN, &e.ProgramNameZH, &e.DepartmentID,
		); err != nil {
			log.Printf("ERROR scanning enrollment: %v", err)
			continue
		}
		results = append(results, e)
	}

	respondJSON(w, http.StatusOK, results)
}

// CreateEnrollment enrolls the user in a program.
// POST /api/v1/enrollments
// Body: {"program_id": "CSIE_FUND"}
func (h *ProgressHandler) CreateEnrollment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req struct {
		ProgramID string `json:"program_id"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.ProgramID == "" {
		respondError(w, http.StatusBadRequest, "program_id is required")
		return
	}

	var enrollment model.UserEnrollment
	err := h.DB.QueryRow(
		context.Background(),
		`INSERT INTO user_enrollment (user_id, program_id)
		 VALUES ($1, $2)
		 RETURNING enrollment_id, user_id, program_id, enrolled_at, is_active`,
		userID, req.ProgramID,
	).Scan(
		&enrollment.EnrollmentID, &enrollment.UserID, &enrollment.ProgramID,
		&enrollment.EnrolledAt, &enrollment.IsActive,
	)
	if err != nil {
		if containsDuplicate(err) {
			respondError(w, http.StatusConflict, "already enrolled in this program")
			return
		}
		log.Printf("ERROR creating enrollment: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to enroll")
		return
	}

	respondJSON(w, http.StatusCreated, enrollment)
}

// DeleteEnrollment removes a program enrollment.
// DELETE /api/v1/enrollments/{id}
func (h *ProgressHandler) DeleteEnrollment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	enrollmentID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid enrollment ID")
		return
	}

	tag, err := h.DB.Exec(
		context.Background(),
		`DELETE FROM user_enrollment WHERE enrollment_id = $1 AND user_id = $2`,
		enrollmentID, userID,
	)
	if err != nil {
		log.Printf("ERROR deleting enrollment: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete enrollment")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "enrollment not found or not yours")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "enrollment removed"})
}

// GetProgress computes academic progress for one enrollment.
// GET /api/v1/enrollments/{id}/progress
//
// This is the key query — it JOINs course_completion with course to sum up
// credits, then computes the percentage. Everything is done in SQL, nothing stored.
func (h *ProgressHandler) GetProgress(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	enrollmentID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid enrollment ID")
		return
	}

	// First verify the enrollment belongs to this user and get the program_id
	var programID string
	err = h.DB.QueryRow(
		context.Background(),
		`SELECT program_id FROM user_enrollment
		 WHERE enrollment_id = $1 AND user_id = $2`,
		enrollmentID, userID,
	).Scan(&programID)
	if err != nil {
		respondError(w, http.StatusNotFound, "enrollment not found")
		return
	}

	// Compute progress: total courses/credits in program vs completed by user
	var progress model.ProgramProgress
	err = h.DB.QueryRow(
		context.Background(),
		`SELECT
			p.program_id,
			p.name_en,
			p.name_zh,
			-- Total courses in the program
			COUNT(c.course_code) AS total_courses,
			-- Courses the student has completed (status = 'completed')
			COUNT(cc.completion_id) FILTER (WHERE cc.status = 'completed') AS completed_courses,
			-- Total credits across all courses in the program
			COALESCE(SUM(c.credits), 0) AS total_credits,
			-- Credits earned (only from completed courses)
			COALESCE(SUM(c.credits) FILTER (WHERE cc.status = 'completed'), 0) AS earned_credits
		 FROM program p
		 JOIN course c ON c.program_id = p.program_id
		 LEFT JOIN course_completion cc
			ON cc.course_code = c.course_code AND cc.user_id = $1
		 WHERE p.program_id = $2
		 GROUP BY p.program_id, p.name_en, p.name_zh`,
		userID, programID,
	).Scan(
		&progress.ProgramID, &progress.ProgramNameEN, &progress.ProgramNameZH,
		&progress.TotalCourses, &progress.CompletedCourses,
		&progress.TotalCredits, &progress.EarnedCredits,
	)
	if err != nil {
		log.Printf("ERROR computing progress: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to compute progress")
		return
	}

	// Compute percentage (avoid division by zero)
	if progress.TotalCredits > 0 {
		progress.ProgressPercent = float64(progress.EarnedCredits) / float64(progress.TotalCredits) * 100.0
	}

	respondJSON(w, http.StatusOK, progress)
}

// ==========================================
// COMPLETIONS — which courses has the student done?
// ==========================================

// ListCompletions returns all course completion records for the user.
// GET /api/v1/completions
func (h *ProgressHandler) ListCompletions(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	rows, err := h.DB.Query(
		context.Background(),
		`SELECT cc.completion_id, cc.user_id, cc.course_code, cc.semester_taken,
		        cc.grade, cc.status, cc.created_at,
		        c.name_en, c.name_zh, c.credits
		 FROM course_completion cc
		 JOIN course c ON c.course_code = cc.course_code
		 WHERE cc.user_id = $1
		 ORDER BY cc.created_at DESC`,
		userID,
	)
	if err != nil {
		log.Printf("ERROR listing completions: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch completions")
		return
	}
	defer rows.Close()

	type CompletionWithCourse struct {
		model.CourseCompletion
		CourseNameEN string `json:"course_name_en"`
		CourseNameZH string `json:"course_name_zh"`
		Credits      int    `json:"credits"`
	}

	var results []CompletionWithCourse
	for rows.Next() {
		var c CompletionWithCourse
		if err := rows.Scan(
			&c.CompletionID, &c.UserID, &c.CourseCode, &c.SemesterTaken,
			&c.Grade, &c.Status, &c.CreatedAt,
			&c.CourseNameEN, &c.CourseNameZH, &c.Credits,
		); err != nil {
			log.Printf("ERROR scanning completion: %v", err)
			continue
		}
		results = append(results, c)
	}

	respondJSON(w, http.StatusOK, results)
}

// CreateCompletion marks a course as completed/in_progress/planned.
// POST /api/v1/completions
// Body: {"course_code": "CSIE_101", "status": "completed", "semester_taken": "112-1", "grade": "A+"}
func (h *ProgressHandler) CreateCompletion(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req struct {
		CourseCode    string  `json:"course_code"`
		Status        string  `json:"status"`
		SemesterTaken *string `json:"semester_taken"`
		Grade         *string `json:"grade"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.CourseCode == "" || req.Status == "" {
		respondError(w, http.StatusBadRequest, "course_code and status are required")
		return
	}

	// Validate status is one of the allowed ENUM values
	if req.Status != "completed" && req.Status != "in_progress" && req.Status != "planned" {
		respondError(w, http.StatusBadRequest, "status must be completed, in_progress, or planned")
		return
	}

	var completion model.CourseCompletion
	err := h.DB.QueryRow(
		context.Background(),
		`INSERT INTO course_completion (user_id, course_code, status, semester_taken, grade)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING completion_id, user_id, course_code, semester_taken, grade, status, created_at`,
		userID, req.CourseCode, req.Status, req.SemesterTaken, req.Grade,
	).Scan(
		&completion.CompletionID, &completion.UserID, &completion.CourseCode,
		&completion.SemesterTaken, &completion.Grade, &completion.Status, &completion.CreatedAt,
	)
	if err != nil {
		if containsDuplicate(err) {
			respondError(w, http.StatusConflict, "completion record already exists for this course")
			return
		}
		log.Printf("ERROR creating completion: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create completion")
		return
	}

	respondJSON(w, http.StatusCreated, completion)
}

// UpdateCompletion updates status or grade on a completion record.
// PUT /api/v1/completions/{id}
func (h *ProgressHandler) UpdateCompletion(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	completionID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid completion ID")
		return
	}

	var req struct {
		Status        *string `json:"status"`
		SemesterTaken *string `json:"semester_taken"`
		Grade         *string `json:"grade"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.Status != nil {
		if *req.Status != "completed" && *req.Status != "in_progress" && *req.Status != "planned" {
			respondError(w, http.StatusBadRequest, "status must be completed, in_progress, or planned")
			return
		}
	}

	var completion model.CourseCompletion
	err = h.DB.QueryRow(
		context.Background(),
		`UPDATE course_completion
		 SET status = COALESCE($1, status),
		     semester_taken = COALESCE($2, semester_taken),
		     grade = COALESCE($3, grade)
		 WHERE completion_id = $4 AND user_id = $5
		 RETURNING completion_id, user_id, course_code, semester_taken, grade, status, created_at`,
		req.Status, req.SemesterTaken, req.Grade, completionID, userID,
	).Scan(
		&completion.CompletionID, &completion.UserID, &completion.CourseCode,
		&completion.SemesterTaken, &completion.Grade, &completion.Status, &completion.CreatedAt,
	)
	if err != nil {
		respondError(w, http.StatusNotFound, "completion not found or not yours")
		return
	}

	respondJSON(w, http.StatusOK, completion)
}

// DeleteCompletion removes a completion record.
// DELETE /api/v1/completions/{id}
func (h *ProgressHandler) DeleteCompletion(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	completionID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid completion ID")
		return
	}

	tag, err := h.DB.Exec(
		context.Background(),
		`DELETE FROM course_completion WHERE completion_id = $1 AND user_id = $2`,
		completionID, userID,
	)
	if err != nil {
		log.Printf("ERROR deleting completion: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete completion")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "completion not found or not yours")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "completion removed"})
}

// containsDuplicate checks if a pgx error is a unique constraint violation.
func containsDuplicate(err error) bool {
	return err != nil && (
		// pgx wraps the PG error; the SQLSTATE for unique violation is 23505
		strContains(err.Error(), "duplicate key") ||
		strContains(err.Error(), "23505"))
}

// strContains is a simple substring check to avoid importing strings.
func strContains(s, substr string) bool {
	return len(substr) <= len(s) && searchStr(s, substr)
}

func searchStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
