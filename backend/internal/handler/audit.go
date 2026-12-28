// Graduation audit — what is still missing in each enrolled program.
//
// Builds on the same rules as progress and the planner: a course counts as
// done when the student completed it or an equivalent course (doneCTE).
//
// SQL techniques worth pointing out:
//   - missing required courses = required courses EXCEPT done courses
//   - shared courses = courses grouped by equivalence class, HAVING them
//     appear in more than one of the student's programs
package handler

import (
	"context"
	"log"
	"net/http"
	"sort"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AuditHandler holds the DB pool for the graduation audit.
type AuditHandler struct {
	DB *pgxpool.Pool
}

// equivalenceRep is the representative of a course's equivalence class
// (lowest course_id among equivalents), used to count a twin pair once.
const equivalenceRep = `(SELECT MIN(equivalent_course_id) FROM course_equivalence
	WHERE course_id = c.course_id)`

// ProgramAudit is one enrolled program's audit result.
type ProgramAudit struct {
	model.ProgramProgress
	// "complete" when the credit target is reached and no required course
	// is missing, otherwise "incomplete".
	Status          string         `json:"status"`
	MissingRequired []model.Course `json:"missing_required"`
	InProgress      []model.Course `json:"in_progress"`
}

// SharedCourse is a course (equivalence class) counting toward 2+ programs.
type SharedCourse struct {
	CourseCodes []string `json:"course_codes"`
	ProgramIDs  []string `json:"program_ids"`
	NameEN      string   `json:"name_en"`
	NameZH      string   `json:"name_zh"`
	Credits     int      `json:"credits"`
	Completed   bool     `json:"completed"`
}

// GetAudit returns the graduation audit for the current student.
// GET /api/v1/audit
//
// Response:
//
//	{"programs": [{...progress, "status": "incomplete",
//	               "missing_required": [...], "in_progress": [...]}],
//	 "shared_courses": [{"course_codes": ["BM_E111", "BM_E201"], "program_ids": [...], ...}],
//	 "summary": {"programs": 2, "complete": 0, "distinct_credits_earned": 9}}
func (h *AuditHandler) GetAudit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := middleware.GetUserID(ctx)

	progress, err := listProgress(ctx, h.DB, userID)
	if err != nil {
		log.Printf("ERROR computing progress for audit: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to compute audit")
		return
	}

	programs := []ProgramAudit{}
	complete := 0
	for _, p := range progress {
		missing, err := queryCourses(ctx, h.DB,
			`WITH `+doneCTE+`
			 SELECT `+courseColumns+` FROM course c
			 WHERE c.course_id IN (
			     SELECT course_id FROM course WHERE program_id = $2 AND required_in_track
			     EXCEPT
			     SELECT course_id FROM done
			 )`+courseOrder,
			userID, p.ProgramID)
		if err != nil {
			log.Printf("ERROR computing missing courses: %v", err)
			respondError(w, http.StatusInternalServerError, "failed to compute audit")
			return
		}
		inProgress, err := h.inProgressCourses(ctx, userID, p.ProgramID)
		if err != nil {
			log.Printf("ERROR listing in-progress courses: %v", err)
			respondError(w, http.StatusInternalServerError, "failed to compute audit")
			return
		}

		a := ProgramAudit{ProgramProgress: p, MissingRequired: missing, InProgress: inProgress, Status: "incomplete"}
		if p.TargetCredits > 0 && p.RemainingCredits == 0 && len(missing) == 0 {
			a.Status = "complete"
			complete++
		}
		programs = append(programs, a)
	}
	// listProgress returns a map; keep a stable order (enrollment order)
	sort.Slice(programs, func(i, j int) bool { return programs[i].EnrollmentID < programs[j].EnrollmentID })

	shared, err := h.sharedCourses(ctx, userID)
	if err != nil {
		log.Printf("ERROR computing shared courses: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to compute audit")
		return
	}

	// Credits earned across all enrolled programs, counting each
	// equivalence class once (BM_E111 and BM_E201 are one 3-credit course).
	var distinctCredits int
	err = h.DB.QueryRow(ctx,
		`WITH `+doneCTE+`
		 SELECT COALESCE(SUM(credits), 0) FROM (
		     SELECT DISTINCT ON (rep) rep, credits FROM (
		         SELECT `+equivalenceRep+` AS rep, c.credits
		         FROM course c
		         WHERE c.course_id IN (SELECT course_id FROM done)
		           AND c.program_id IN (SELECT program_id FROM user_enrollment WHERE user_id = $1)
		     ) classes
		     ORDER BY rep
		 ) distinct_classes`,
		userID,
	).Scan(&distinctCredits)
	if err != nil {
		log.Printf("ERROR summing distinct credits: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to compute audit")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"programs":       programs,
		"shared_courses": shared,
		"summary": map[string]int{
			"programs":                len(programs),
			"complete":                complete,
			"distinct_credits_earned": distinctCredits,
		},
	})
}

// inProgressCourses lists courses of a program the student is taking now
// (directly or via an equivalent) and has not already completed.
func (h *AuditHandler) inProgressCourses(ctx context.Context, userID int, programID string) ([]model.Course, error) {
	return queryCourses(ctx, h.DB,
		`WITH `+doneCTE+`
		 SELECT `+courseColumns+` FROM course c
		 WHERE c.program_id = $2
		   AND c.course_id NOT IN (SELECT course_id FROM done)
		   AND EXISTS (
		       SELECT 1 FROM course_equivalence eq
		       JOIN course_completion cc ON cc.course_id = eq.equivalent_course_id
		       WHERE eq.course_id = c.course_id AND cc.user_id = $1 AND cc.status = 'in_progress')`+courseOrder,
		userID, programID)
}

// sharedCourses finds equivalence classes that appear in more than one of
// the student's enrolled programs.
func (h *AuditHandler) sharedCourses(ctx context.Context, userID int) ([]SharedCourse, error) {
	rows, err := h.DB.Query(ctx,
		`WITH `+doneCTE+`
		 SELECT array_agg(DISTINCT c.course_code ORDER BY c.course_code),
		        array_agg(DISTINCT c.program_id ORDER BY c.program_id),
		        MIN(c.name_en), MIN(c.name_zh), MAX(c.credits),
		        bool_or(c.course_id IN (SELECT course_id FROM done))
		 FROM course c
		 WHERE c.program_id IN (SELECT program_id FROM user_enrollment WHERE user_id = $1)
		 GROUP BY `+equivalenceRep+`
		 HAVING COUNT(DISTINCT c.program_id) > 1
		 ORDER BY MIN(c.course_code)`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	shared := []SharedCourse{}
	for rows.Next() {
		var s SharedCourse
		if err := rows.Scan(&s.CourseCodes, &s.ProgramIDs, &s.NameEN, &s.NameZH, &s.Credits, &s.Completed); err != nil {
			return nil, err
		}
		shared = append(shared, s)
	}
	return shared, rows.Err()
}
