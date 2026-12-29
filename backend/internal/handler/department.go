// Department and Program handlers — read-only endpoints for browsing curricula.
//
// These are public endpoints (no auth required) because course catalog
// data is not sensitive and we want prospective students to browse too.
package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DepartmentHandler holds the DB pool for department/program/course queries.
type DepartmentHandler struct {
	DB *pgxpool.Pool
}

// courseColumns matches scanCourse; columns are qualified with "c." so the
// list can be used in queries that join other tables. The last column lists
// the codes of equivalent courses (same course in another program).
const courseColumns = `c.course_id, c.course_code, c.program_id, c.name_en, c.name_zh,
	c.credits, c.typical_year, c.typical_semester, c.required_in_track,
	COALESCE((SELECT array_agg(ec.course_code ORDER BY ec.course_code)
	          FROM course_equivalence eq
	          JOIN course ec ON ec.course_id = eq.equivalent_course_id
	          WHERE eq.course_id = c.course_id AND eq.equivalent_course_id <> c.course_id),
	         '{}') AS equivalent_codes`

// courseOrder lists courses in curriculum order: year, then semester.
const courseOrder = ` ORDER BY c.typical_year NULLS LAST, c.typical_semester NULLS LAST, c.course_code`

func scanCourse(row pgx.Row) (model.Course, error) {
	var c model.Course
	err := row.Scan(&c.CourseID, &c.CourseCode, &c.ProgramID, &c.NameEN, &c.NameZH,
		&c.Credits, &c.TypicalYear, &c.TypicalSemester, &c.RequiredInTrack, &c.EquivalentCodes)
	return c, err
}

// queryCourses runs a course query and collects the rows.
// It always returns a non-nil slice so the JSON response is [] not null.
func queryCourses(ctx context.Context, db *pgxpool.Pool, sql string, args ...interface{}) ([]model.Course, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	courses := []model.Course{}
	for rows.Next() {
		c, err := scanCourse(rows)
		if err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}
	return courses, rows.Err()
}

const programColumns = `program_id, department_id, name_en, name_zh, required_credits, program_type,
	offered_from, offered_until`

func scanProgram(row pgx.Row) (model.Program, error) {
	var p model.Program
	err := row.Scan(&p.ProgramID, &p.DepartmentID, &p.NameEN, &p.NameZH, &p.RequiredCredits, &p.ProgramType,
		&p.OfferedFrom, &p.OfferedUntil)
	return p, err
}

// ListDepartments returns all departments.
// GET /api/v1/departments
func (h *DepartmentHandler) ListDepartments(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(
		r.Context(),
		`SELECT department_id, name_en, name_zh, college_en, college_zh, student_id_code
		 FROM department
		 ORDER BY department_id`,
	)
	if err != nil {
		log.Printf("ERROR listing departments: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch departments")
		return
	}
	defer rows.Close()

	departments := []model.Department{}
	for rows.Next() {
		var d model.Department
		if err := rows.Scan(&d.DepartmentID, &d.NameEN, &d.NameZH, &d.CollegeEN, &d.CollegeZH, &d.StudentIDCode); err != nil {
			log.Printf("ERROR scanning department: %v", err)
			continue
		}
		departments = append(departments, d)
	}

	respondJSON(w, http.StatusOK, departments)
}

// GetDepartment returns a single department by ID.
// GET /api/v1/departments/{id}
func (h *DepartmentHandler) GetDepartment(w http.ResponseWriter, r *http.Request) {
	id := strings.ToUpper(chi.URLParam(r, "id"))

	var d model.Department
	err := h.DB.QueryRow(
		r.Context(),
		`SELECT department_id, name_en, name_zh, college_en, college_zh, student_id_code
		 FROM department WHERE department_id = $1`,
		id,
	).Scan(&d.DepartmentID, &d.NameEN, &d.NameZH, &d.CollegeEN, &d.CollegeZH, &d.StudentIDCode)
	if err != nil {
		respondError(w, http.StatusNotFound, "department not found")
		return
	}

	respondJSON(w, http.StatusOK, d)
}

// ListPrograms returns all programs for a department.
// GET /api/v1/departments/{id}/programs
func (h *DepartmentHandler) ListPrograms(w http.ResponseWriter, r *http.Request) {
	deptID := strings.ToUpper(chi.URLParam(r, "id"))

	rows, err := h.DB.Query(
		r.Context(),
		`SELECT `+programColumns+`
		 FROM program
		 WHERE department_id = $1
		 ORDER BY program_type, program_id`,
		deptID,
	)
	if err != nil {
		log.Printf("ERROR listing programs: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch programs")
		return
	}
	defer rows.Close()

	programs := []model.Program{}
	for rows.Next() {
		p, err := scanProgram(rows)
		if err != nil {
			log.Printf("ERROR scanning program: %v", err)
			continue
		}
		programs = append(programs, p)
	}

	respondJSON(w, http.StatusOK, programs)
}

// GetProgram returns a program with all its courses.
// GET /api/v1/programs/{id}
//
// This returns the program info plus a "courses" array nested in the response,
// which is handy for the frontend to display a program page.
func (h *DepartmentHandler) GetProgram(w http.ResponseWriter, r *http.Request) {
	programID := strings.ToUpper(chi.URLParam(r, "id"))

	p, err := scanProgram(h.DB.QueryRow(
		r.Context(),
		`SELECT `+programColumns+` FROM program WHERE program_id = $1`,
		programID,
	))
	if err != nil {
		respondError(w, http.StatusNotFound, "program not found")
		return
	}

	courses, err := queryCourses(r.Context(), h.DB,
		`SELECT `+courseColumns+` FROM course c WHERE c.program_id = $1`+courseOrder,
		programID,
	)
	if err != nil {
		log.Printf("ERROR listing courses: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch courses")
		return
	}

	// Build combined response
	type ProgramWithCourses struct {
		model.Program
		Courses []model.Course `json:"courses"`
	}

	respondJSON(w, http.StatusOK, ProgramWithCourses{
		Program: p,
		Courses: courses,
	})
}

// ListProgramCourses returns just the courses of a program.
// GET /api/v1/programs/{id}/courses
func (h *DepartmentHandler) ListProgramCourses(w http.ResponseWriter, r *http.Request) {
	programID := strings.ToUpper(chi.URLParam(r, "id"))

	var exists bool
	if err := h.DB.QueryRow(r.Context(),
		`SELECT EXISTS (SELECT 1 FROM program WHERE program_id = $1)`, programID,
	).Scan(&exists); err != nil || !exists {
		respondError(w, http.StatusNotFound, "program not found")
		return
	}

	courses, err := queryCourses(r.Context(), h.DB,
		`SELECT `+courseColumns+` FROM course c WHERE c.program_id = $1`+courseOrder,
		programID,
	)
	if err != nil {
		log.Printf("ERROR listing courses: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch courses")
		return
	}

	respondJSON(w, http.StatusOK, courses)
}

// ListCourses returns courses with optional filters.
// GET /api/v1/courses?department_id=CSIE&program_id=X&year=Y&semester=Z&required=true&q=data
//
// q matches the course code or either name as a case-insensitive substring,
// or the English name fuzzily (typos are tolerated).
func (h *DepartmentHandler) ListCourses(w http.ResponseWriter, r *http.Request) {
	query := `SELECT ` + courseColumns + `
	          FROM course c
	          JOIN program p ON p.program_id = c.program_id
	          WHERE 1=1`
	var args []interface{}
	argIdx := 1
	params := r.URL.Query()

	// addFilter appends "AND <cond> $N" with the next placeholder.
	addFilter := func(cond string, value interface{}) {
		query += ` AND ` + cond + ` $` + itoa(argIdx)
		args = append(args, value)
		argIdx++
	}

	if dept := params.Get("department_id"); dept != "" {
		addFilter(`p.department_id =`, strings.ToUpper(dept))
	}
	if pid := params.Get("program_id"); pid != "" {
		addFilter(`c.program_id =`, strings.ToUpper(pid))
	}
	for _, f := range []struct{ param, column string }{
		{"year", "c.typical_year"},
		{"semester", "c.typical_semester"},
	} {
		if v := params.Get(f.param); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				respondError(w, http.StatusBadRequest, f.param+" must be an integer")
				return
			}
			addFilter(f.column+` =`, n)
		}
	}
	if req := params.Get("required"); req != "" {
		b, err := strconv.ParseBool(req)
		if err != nil {
			respondError(w, http.StatusBadRequest, "required must be true or false")
			return
		}
		addFilter(`c.required_in_track =`, b)
	}
	if q := strings.TrimSpace(params.Get("q")); q != "" {
		// Substring match on code or either name (ILIKE wildcards in q are
		// escaped so input is literal), or a fuzzy English-name match via
		// trigram word similarity, so "algoritm" still finds "Algorithm
		// Design and Analysis". All three use idx_course_search_trgm.
		patIdx, qIdx := itoa(argIdx), itoa(argIdx+1)
		query += ` AND (c.course_code ILIKE $` + patIdx +
			` OR c.name_en ILIKE $` + patIdx +
			` OR c.name_zh ILIKE $` + patIdx +
			` OR $` + qIdx + ` <% c.name_en)`
		args = append(args, "%"+escapeLike(q)+"%", q)
		argIdx += 2
	}

	query += ` ORDER BY c.program_id, c.typical_year NULLS LAST, c.typical_semester NULLS LAST, c.course_code`

	courses, err := queryCourses(r.Context(), h.DB, query, args...)
	if err != nil {
		log.Printf("ERROR listing courses: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch courses")
		return
	}

	respondJSON(w, http.StatusOK, courses)
}

// GetCourse returns one course with its program, department, and a
// summary of its reviews (count and average ratings).
// GET /api/v1/courses/{code}
func (h *DepartmentHandler) GetCourse(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(chi.URLParam(r, "code"))

	type CourseDetail struct {
		model.Course
		Program       model.Program       `json:"program"`
		Department    model.Department    `json:"department"`
		ReviewSummary model.ReviewSummary `json:"review_summary"`
	}

	var d CourseDetail
	err := h.DB.QueryRow(
		r.Context(),
		`SELECT `+courseColumns+`,
		        p.program_id, p.department_id, p.name_en, p.name_zh, p.required_credits, p.program_type,
		        p.offered_from, p.offered_until,
		        dep.department_id, dep.name_en, dep.name_zh, dep.college_en, dep.college_zh,
		        COUNT(rv.review_id),
		        AVG(rv.rating)::float8, AVG(rv.difficulty)::float8, AVG(rv.workload)::float8
		 FROM course c
		 JOIN program p ON p.program_id = c.program_id
		 JOIN department dep ON dep.department_id = p.department_id
		 LEFT JOIN course_review rv ON rv.course_id = c.course_id
		 WHERE c.course_code = $1
		 GROUP BY c.course_id, p.program_id, dep.department_id`,
		code,
	).Scan(
		&d.CourseID, &d.CourseCode, &d.ProgramID, &d.NameEN, &d.NameZH,
		&d.Credits, &d.TypicalYear, &d.TypicalSemester, &d.RequiredInTrack, &d.EquivalentCodes,
		&d.Program.ProgramID, &d.Program.DepartmentID, &d.Program.NameEN, &d.Program.NameZH,
		&d.Program.RequiredCredits, &d.Program.ProgramType, &d.Program.OfferedFrom, &d.Program.OfferedUntil,
		&d.Department.DepartmentID, &d.Department.NameEN, &d.Department.NameZH,
		&d.Department.CollegeEN, &d.Department.CollegeZH,
		&d.ReviewSummary.ReviewCount,
		&d.ReviewSummary.AvgRating, &d.ReviewSummary.AvgDifficulty, &d.ReviewSummary.AvgWorkload,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "course not found")
		return
	}
	if err != nil {
		log.Printf("ERROR fetching course: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch course")
		return
	}

	respondJSON(w, http.StatusOK, d)
}
