// Department and Program handlers — read-only endpoints for browsing curricula.
//
// These are public endpoints (no auth required) because course catalog
// data is not sensitive and we want prospective students to browse too.
package handler

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DepartmentHandler holds the DB pool for department/program/course queries.
type DepartmentHandler struct {
	DB *pgxpool.Pool
}

// ListDepartments returns all departments.
// GET /api/v1/departments
func (h *DepartmentHandler) ListDepartments(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(
		context.Background(),
		`SELECT department_id, name_en, name_zh, college_en, college_zh
		 FROM department
		 ORDER BY department_id`,
	)
	if err != nil {
		log.Printf("ERROR listing departments: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch departments")
		return
	}
	defer rows.Close()

	var departments []model.Department
	for rows.Next() {
		var d model.Department
		if err := rows.Scan(&d.DepartmentID, &d.NameEN, &d.NameZH, &d.CollegeEN, &d.CollegeZH); err != nil {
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
	id := chi.URLParam(r, "id")

	var d model.Department
	err := h.DB.QueryRow(
		context.Background(),
		`SELECT department_id, name_en, name_zh, college_en, college_zh
		 FROM department WHERE department_id = $1`,
		id,
	).Scan(&d.DepartmentID, &d.NameEN, &d.NameZH, &d.CollegeEN, &d.CollegeZH)
	if err != nil {
		respondError(w, http.StatusNotFound, "department not found")
		return
	}

	respondJSON(w, http.StatusOK, d)
}

// ListPrograms returns all programs for a department.
// GET /api/v1/departments/{id}/programs
func (h *DepartmentHandler) ListPrograms(w http.ResponseWriter, r *http.Request) {
	deptID := chi.URLParam(r, "id")

	rows, err := h.DB.Query(
		context.Background(),
		`SELECT program_id, department_id, name_en, name_zh, required_credits, program_type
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

	var programs []model.Program
	for rows.Next() {
		var p model.Program
		if err := rows.Scan(&p.ProgramID, &p.DepartmentID, &p.NameEN, &p.NameZH, &p.RequiredCredits, &p.ProgramType); err != nil {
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
	programID := chi.URLParam(r, "id")

	// Get program info
	var p model.Program
	err := h.DB.QueryRow(
		context.Background(),
		`SELECT program_id, department_id, name_en, name_zh, required_credits, program_type
		 FROM program WHERE program_id = $1`,
		programID,
	).Scan(&p.ProgramID, &p.DepartmentID, &p.NameEN, &p.NameZH, &p.RequiredCredits, &p.ProgramType)
	if err != nil {
		respondError(w, http.StatusNotFound, "program not found")
		return
	}

	// Get courses for this program
	rows, err := h.DB.Query(
		context.Background(),
		`SELECT course_code, program_id, name_en, name_zh, credits,
		        typical_year, typical_semester, required_in_track
		 FROM course
		 WHERE program_id = $1
		 ORDER BY typical_year NULLS LAST, typical_semester NULLS LAST, course_code`,
		programID,
	)
	if err != nil {
		log.Printf("ERROR listing courses: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch courses")
		return
	}
	defer rows.Close()

	var courses []model.Course
	for rows.Next() {
		var c model.Course
		if err := rows.Scan(&c.CourseCode, &c.ProgramID, &c.NameEN, &c.NameZH, &c.Credits, &c.TypicalYear, &c.TypicalSemester, &c.RequiredInTrack); err != nil {
			log.Printf("ERROR scanning course: %v", err)
			continue
		}
		courses = append(courses, c)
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

// ListCourses returns courses with optional filters.
// GET /api/v1/courses?program_id=X&year=Y&semester=Z
func (h *DepartmentHandler) ListCourses(w http.ResponseWriter, r *http.Request) {
	query := `SELECT course_code, program_id, name_en, name_zh, credits,
	                 typical_year, typical_semester, required_in_track
	          FROM course WHERE 1=1`
	var args []interface{}
	argIdx := 1

	// Optional filters via query params
	if pid := r.URL.Query().Get("program_id"); pid != "" {
		query += ` AND program_id = $` + itoa(argIdx)
		args = append(args, pid)
		argIdx++
	}
	if year := r.URL.Query().Get("year"); year != "" {
		query += ` AND typical_year = $` + itoa(argIdx)
		args = append(args, year)
		argIdx++
	}
	if sem := r.URL.Query().Get("semester"); sem != "" {
		query += ` AND typical_semester = $` + itoa(argIdx)
		args = append(args, sem)
		argIdx++
	}

	query += ` ORDER BY program_id, typical_year NULLS LAST, course_code`

	rows, err := h.DB.Query(context.Background(), query, args...)
	if err != nil {
		log.Printf("ERROR listing courses: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch courses")
		return
	}
	defer rows.Close()

	var courses []model.Course
	for rows.Next() {
		var c model.Course
		if err := rows.Scan(&c.CourseCode, &c.ProgramID, &c.NameEN, &c.NameZH, &c.Credits, &c.TypicalYear, &c.TypicalSemester, &c.RequiredInTrack); err != nil {
			log.Printf("ERROR scanning course: %v", err)
			continue
		}
		courses = append(courses, c)
	}

	respondJSON(w, http.StatusOK, courses)
}

// itoa converts an int to a string — avoids importing strconv for one use.
func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}
