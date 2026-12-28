// Course planning handlers — prerequisites and "what can I take next?".
//
// Prerequisites form a directed acyclic graph in course_prerequisite
// (acyclic by trigger). Two ideas are reused by every query here:
//
//   - The full chain of a course is a recursive CTE walking that graph.
//   - A prerequisite is "met" when the student completed it or an
//     equivalent course (course_equivalence view), matching how progress
//     is counted.
package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PlannerHandler holds the DB pool for prerequisite/planning endpoints.
type PlannerHandler struct {
	DB *pgxpool.Pool
}

// doneCTE defines "done": the course_ids user $1 has effectively completed.
// Joining through course_equivalence means completing BM_E111 also puts
// BM_E201 in the set.
const doneCTE = `done AS (
	SELECT DISTINCT eq.course_id
	FROM course_completion cc
	JOIN course_equivalence eq ON eq.equivalent_course_id = cc.course_id
	WHERE cc.user_id = $1 AND cc.status = 'completed'
)`

// GetPrerequisites returns a course's prerequisite chain and what it unlocks.
// GET /api/v1/courses/{code}/prerequisites
//
// Response:
//
//	{"course_code": "CSIE_203",
//	 "prerequisites": [{...course, "depth": 1, "met": true}, ...],  // depth 1 = direct
//	 "unlocks": [{...course}],
//	 "all_met": false}
//
// "met" and "all_met" are null for logged-out viewers.
func (h *PlannerHandler) GetPrerequisites(w http.ResponseWriter, r *http.Request) {
	viewerID := middleware.GetUserID(r.Context())
	code := strings.ToUpper(chi.URLParam(r, "code"))

	var courseID int
	err := h.DB.QueryRow(r.Context(), `SELECT course_id FROM course WHERE course_code = $1`, code).Scan(&courseID)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "course not found")
		return
	}
	if err != nil {
		log.Printf("ERROR looking up course: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch prerequisites")
		return
	}

	// Walk the graph from the course towards its prerequisites. The graph is
	// acyclic, so the recursion terminates; a course reachable along two
	// paths keeps its shortest depth.
	rows, err := h.DB.Query(r.Context(),
		`WITH RECURSIVE chain(course_id, depth) AS (
		     SELECT prereq_course_id, 1 FROM course_prerequisite WHERE course_id = $2
		     UNION ALL
		     SELECT cp.prereq_course_id, chain.depth + 1
		     FROM course_prerequisite cp
		     JOIN chain ON cp.course_id = chain.course_id
		 ), `+doneCTE+`
		 SELECT `+courseColumns+`, MIN(chain.depth) AS depth,
		        c.course_id IN (SELECT course_id FROM done) AS met
		 FROM chain
		 JOIN course c ON c.course_id = chain.course_id
		 GROUP BY c.course_id
		 ORDER BY depth, c.course_code`,
		viewerID, courseID,
	)
	if err != nil {
		log.Printf("ERROR walking prerequisites: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch prerequisites")
		return
	}
	defer rows.Close()

	prereqs := []model.PrerequisiteCourse{}
	allMet := true
	for rows.Next() {
		var p model.PrerequisiteCourse
		var met bool
		if err := rows.Scan(
			&p.CourseID, &p.CourseCode, &p.ProgramID, &p.NameEN, &p.NameZH,
			&p.Credits, &p.TypicalYear, &p.TypicalSemester, &p.RequiredInTrack, &p.EquivalentCodes,
			&p.Depth, &met,
		); err != nil {
			log.Printf("ERROR scanning prerequisite: %v", err)
			respondError(w, http.StatusInternalServerError, "failed to fetch prerequisites")
			return
		}
		if viewerID != 0 {
			p.Met = &met
		}
		allMet = allMet && met
		prereqs = append(prereqs, p)
	}
	rows.Close()

	unlocks, err := queryCourses(r.Context(), h.DB,
		`SELECT `+courseColumns+`
		 FROM course_prerequisite cp
		 JOIN course c ON c.course_id = cp.course_id
		 WHERE cp.prereq_course_id = $1`+courseOrder,
		courseID,
	)
	if err != nil {
		log.Printf("ERROR listing unlocked courses: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch prerequisites")
		return
	}

	resp := map[string]interface{}{
		"course_code":   code,
		"prerequisites": prereqs,
		"unlocks":       unlocks,
		"all_met":       nil,
	}
	if viewerID != 0 {
		resp["all_met"] = allMet
	}
	respondJSON(w, http.StatusOK, resp)
}
