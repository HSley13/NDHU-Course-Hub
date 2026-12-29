// Academic progress handlers — enrollment and course completion tracking.
//
// This is the core "academic tracker" feature:
//  1. Student enrolls in a program (e.g., CSIE Fundamental)
//  2. Student marks courses as completed / in_progress / planned
//  3. Progress endpoint computes credits earned vs total — NEVER stored
//
// Why compute progress at query time instead of storing it?
//   - Avoids update anomalies: if a course's credits change or a completion
//     is deleted, we'd have to find and update every affected enrollment's
//     progress. Computing fresh each time is simpler and always correct.
package handler

import (
	"context"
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

// ProgressHandler holds the DB pool for enrollment and completion endpoints.
type ProgressHandler struct {
	DB *pgxpool.Pool
}

// ==========================================
// PROGRESS — computed, never stored
// ==========================================

// progressQuery aggregates one row per enrollment of user $1.
//
// LEFT JOINs keep programs with no courses (they'd vanish with an inner
// join) and courses the student hasn't touched yet.
//
// A course's effective status comes from the student's records for any
// equivalent course (see the course_equivalence view), so completing
// BM_E111 also completes BM_E201. The LATERAL subquery picks the best
// status: completion_status_enum is declared completed < in_progress <
// planned, so MIN() prefers completed.
const progressQuery = `SELECT
	e.enrollment_id, p.program_id, p.name_en, p.name_zh, p.required_credits,
	COUNT(c.course_id) AS total_courses,
	COUNT(*) FILTER (WHERE s.status = 'completed')   AS completed_courses,
	COUNT(*) FILTER (WHERE s.status = 'in_progress') AS in_progress_courses,
	COUNT(*) FILTER (WHERE s.status = 'planned')     AS planned_courses,
	COALESCE(SUM(c.credits), 0) AS total_credits,
	COALESCE(SUM(c.credits) FILTER (WHERE s.status = 'completed'), 0) AS earned_credits
	FROM user_enrollment e
	JOIN program p ON p.program_id = e.program_id
	LEFT JOIN course c ON c.program_id = p.program_id
	LEFT JOIN LATERAL (
		SELECT MIN(cc.status) AS status
		FROM course_equivalence eq
		JOIN course_completion cc
		  ON cc.course_id = eq.equivalent_course_id AND cc.user_id = e.user_id
		WHERE eq.course_id = c.course_id
	) s ON true
	WHERE e.user_id = $1`

const progressGroupBy = ` GROUP BY e.enrollment_id, p.program_id`

func scanProgress(row pgx.Row) (model.ProgramProgress, error) {
	var pr model.ProgramProgress
	var requiredCredits int
	err := row.Scan(
		&pr.EnrollmentID, &pr.ProgramID, &pr.ProgramNameEN, &pr.ProgramNameZH, &requiredCredits,
		&pr.TotalCourses, &pr.CompletedCourses, &pr.InProgressCourses, &pr.PlannedCourses,
		&pr.TotalCredits, &pr.EarnedCredits,
	)
	if err != nil {
		return pr, err
	}
	computeProgress(&pr, requiredCredits)
	return pr, nil
}

// computeProgress fills TargetCredits, RemainingCredits and ProgressPercent.
//
// Elective tracks often require only some of their courses (e.g. 21 of 40
// credits), so the target is the program's required_credits when set;
// programs seeded with 0 have no fixed requirement and use the sum of all
// their course credits. Progress is capped at 100%.
func computeProgress(pr *model.ProgramProgress, requiredCredits int) {
	pr.TargetCredits = requiredCredits
	if pr.TargetCredits <= 0 {
		pr.TargetCredits = pr.TotalCredits
	}

	pr.RemainingCredits = pr.TargetCredits - pr.EarnedCredits
	if pr.RemainingCredits < 0 {
		pr.RemainingCredits = 0
	}

	pr.ProgressPercent = 0
	if pr.TargetCredits > 0 {
		pr.ProgressPercent = float64(pr.EarnedCredits) / float64(pr.TargetCredits) * 100.0
		if pr.ProgressPercent > 100 {
			pr.ProgressPercent = 100
		}
	}
}

// listProgress returns progress for every enrollment of userID, keyed by
// enrollment_id.
func listProgress(ctx context.Context, db *pgxpool.Pool, userID int) (map[int]model.ProgramProgress, error) {
	rows, err := db.Query(ctx, progressQuery+progressGroupBy, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[int]model.ProgramProgress{}
	for rows.Next() {
		pr, err := scanProgress(rows)
		if err != nil {
			return nil, err
		}
		out[pr.EnrollmentID] = pr
	}
	return out, rows.Err()
}

// ==========================================
// ENROLLMENTS — which programs is the student in?
// ==========================================

// ListEnrollments returns all program enrollments for the authenticated user,
// each with its computed progress so a dashboard needs only one request.
// GET /api/v1/enrollments
func (h *ProgressHandler) ListEnrollments(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	rows, err := h.DB.Query(
		r.Context(),
		`SELECT e.enrollment_id, e.user_id, e.program_id, e.enrolled_at, e.is_active,
		        p.name_en, p.name_zh, p.department_id, p.program_type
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
		ProgramNameEN string                `json:"program_name_en"`
		ProgramNameZH string                `json:"program_name_zh"`
		DepartmentID  string                `json:"department_id"`
		ProgramType   string                `json:"program_type"`
		Progress      model.ProgramProgress `json:"progress"`
	}

	results := []EnrollmentWithProgram{}
	for rows.Next() {
		var e EnrollmentWithProgram
		if err := rows.Scan(
			&e.EnrollmentID, &e.UserID, &e.ProgramID, &e.EnrolledAt, &e.IsActive,
			&e.ProgramNameEN, &e.ProgramNameZH, &e.DepartmentID, &e.ProgramType,
		); err != nil {
			log.Printf("ERROR scanning enrollment: %v", err)
			continue
		}
		results = append(results, e)
	}
	rows.Close()

	progress, err := listProgress(r.Context(), h.DB, userID)
	if err != nil {
		log.Printf("ERROR computing progress: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to compute progress")
		return
	}
	for i := range results {
		results[i].Progress = progress[results[i].EnrollmentID]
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
		r.Context(),
		`INSERT INTO user_enrollment (user_id, program_id)
		 VALUES ($1, $2)
		 RETURNING enrollment_id, user_id, program_id, enrolled_at, is_active`,
		userID, strings.ToUpper(req.ProgramID),
	).Scan(
		&enrollment.EnrollmentID, &enrollment.UserID, &enrollment.ProgramID,
		&enrollment.EnrolledAt, &enrollment.IsActive,
	)
	if err != nil {
		if isUniqueViolation(err) {
			respondError(w, http.StatusConflict, "already enrolled in this program")
			return
		}
		if isForeignKeyViolation(err) {
			respondError(w, http.StatusNotFound, "program not found")
			return
		}
		// One track per department, offered to the student's entry year
		if msg, ok := ruleViolation(err); ok {
			respondError(w, http.StatusConflict, msg)
			return
		}
		log.Printf("ERROR creating enrollment: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to enroll")
		return
	}

	respondJSON(w, http.StatusCreated, enrollment)
}

// EnrollCore follows every required program of the student's department,
// so first- and second-year students can track their core courses without
// choosing an elective track yet. Programs already followed are skipped.
// POST /api/v1/enrollments/core
func (h *ProgressHandler) EnrollCore(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var deptID *string
	if err := h.DB.QueryRow(r.Context(),
		`SELECT department_id FROM "user" WHERE user_id = $1`, userID).Scan(&deptID); err != nil {
		log.Printf("ERROR looking up department: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to enroll")
		return
	}
	if deptID == nil {
		respondError(w, http.StatusBadRequest, "set your department in your profile first")
		return
	}

	rows, err := h.DB.Query(r.Context(),
		`INSERT INTO user_enrollment (user_id, program_id)
		 SELECT $1, program_id FROM program
		 WHERE department_id = $2 AND program_type = 'required'
		 ON CONFLICT (user_id, program_id) DO NOTHING
		 RETURNING program_id`,
		userID, *deptID)
	if err != nil {
		log.Printf("ERROR enrolling in core programs: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to enroll")
		return
	}
	added, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		log.Printf("ERROR enrolling in core programs: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to enroll")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{"added": added})
}

// DeleteEnrollment removes a program enrollment.
// DELETE /api/v1/enrollments/{id}
//
// Course completions are kept: they belong to the student, not the program
// enrollment, and still count if the student re-enrolls.
func (h *ProgressHandler) DeleteEnrollment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	enrollmentID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid enrollment ID")
		return
	}

	tag, err := h.DB.Exec(
		r.Context(),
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

	// Filtering on e.user_id = $1 also verifies the enrollment is the caller's
	progress, err := scanProgress(h.DB.QueryRow(
		r.Context(),
		progressQuery+` AND e.enrollment_id = $2`+progressGroupBy,
		userID, enrollmentID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "enrollment not found")
		return
	}
	if err != nil {
		log.Printf("ERROR computing progress: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to compute progress")
		return
	}

	respondJSON(w, http.StatusOK, progress)
}

// ==========================================
// COMPLETIONS — which courses has the student done?
// ==========================================

// validCompletionStatus mirrors completion_status_enum.
func validCompletionStatus(s string) bool {
	return s == "completed" || s == "in_progress" || s == "planned"
}

// ListCompletions returns all course completion records for the user.
// GET /api/v1/completions
func (h *ProgressHandler) ListCompletions(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	rows, err := h.DB.Query(
		r.Context(),
		`SELECT cc.completion_id, cc.user_id, cc.course_id, c.course_code, cc.semester_taken,
		        cc.grade, cc.status, cc.created_at,
		        c.name_en, c.name_zh, c.credits, c.program_id
		 FROM course_completion cc
		 JOIN course c ON c.course_id = cc.course_id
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
		ProgramID    string `json:"program_id"`
	}

	results := []CompletionWithCourse{}
	for rows.Next() {
		var c CompletionWithCourse
		if err := rows.Scan(
			&c.CompletionID, &c.UserID, &c.CourseID, &c.CourseCode, &c.SemesterTaken,
			&c.Grade, &c.Status, &c.CreatedAt,
			&c.CourseNameEN, &c.CourseNameZH, &c.Credits, &c.ProgramID,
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
	if !validCompletionStatus(req.Status) {
		respondError(w, http.StatusBadRequest, "status must be completed, in_progress, or planned")
		return
	}
	if msg := validateCompletionFields(req.SemesterTaken, req.Grade); msg != "" {
		respondError(w, http.StatusBadRequest, msg)
		return
	}

	// INSERT ... SELECT resolves the public course_code to course_id;
	// no row returned means the course doesn't exist.
	var completion model.CourseCompletion
	err := h.DB.QueryRow(
		r.Context(),
		`INSERT INTO course_completion (user_id, course_id, status, semester_taken, grade)
		 SELECT $1, course_id, $3, $4, $5 FROM course WHERE course_code = $2
		 RETURNING completion_id, user_id, course_id, semester_taken, grade, status, created_at`,
		userID, strings.ToUpper(req.CourseCode), req.Status, req.SemesterTaken, req.Grade,
	).Scan(
		&completion.CompletionID, &completion.UserID, &completion.CourseID,
		&completion.SemesterTaken, &completion.Grade, &completion.Status, &completion.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "course not found")
		return
	}
	if err != nil {
		if isUniqueViolation(err) {
			respondError(w, http.StatusConflict, "completion record already exists for this course")
			return
		}
		log.Printf("ERROR creating completion: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create completion")
		return
	}
	completion.CourseCode = strings.ToUpper(req.CourseCode)

	respondJSON(w, http.StatusCreated, completion)
}

// validateCompletionFields checks lengths against the VARCHAR columns.
func validateCompletionFields(semester, grade *string) string {
	if semester != nil && len(*semester) > 20 {
		return "semester_taken must be at most 20 characters"
	}
	if grade != nil && len(*grade) > 5 {
		return "grade must be at most 5 characters"
	}
	return ""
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

	if req.Status != nil && !validCompletionStatus(*req.Status) {
		respondError(w, http.StatusBadRequest, "status must be completed, in_progress, or planned")
		return
	}
	if msg := validateCompletionFields(req.SemesterTaken, req.Grade); msg != "" {
		respondError(w, http.StatusBadRequest, msg)
		return
	}

	var completion model.CourseCompletion
	err = h.DB.QueryRow(
		r.Context(),
		`UPDATE course_completion cc
		 SET status = COALESCE($1, cc.status),
		     semester_taken = COALESCE($2, cc.semester_taken),
		     grade = COALESCE($3, cc.grade)
		 FROM course c
		 WHERE c.course_id = cc.course_id AND cc.completion_id = $4 AND cc.user_id = $5
		 RETURNING cc.completion_id, cc.user_id, cc.course_id, c.course_code,
		           cc.semester_taken, cc.grade, cc.status, cc.created_at`,
		req.Status, req.SemesterTaken, req.Grade, completionID, userID,
	).Scan(
		&completion.CompletionID, &completion.UserID, &completion.CourseID, &completion.CourseCode,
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
		r.Context(),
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
