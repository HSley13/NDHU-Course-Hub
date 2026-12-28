package router

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// addPrereqInTx tries to insert one prerequisite edge inside a transaction
// that is always rolled back, so the shared seed data stays untouched.
func addPrereqInTx(t *testing.T, course, prereq string) error {
	t.Helper()
	ctx := context.Background()
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx,
		`INSERT INTO course_prerequisite (course_id, prereq_course_id)
		 SELECT c.course_id, p.course_id FROM course c, course p
		 WHERE c.course_code = $1 AND p.course_code = $2`,
		course, prereq)
	return err
}

func sqlState(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func TestPrerequisiteSeedData(t *testing.T) {
	if testPool == nil {
		t.Skip("integration tests skipped (-short)")
	}
	var n int
	if err := testPool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM course_prerequisite`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	// data/prerequisites.sql lists 16 pairs; fewer means a code didn't resolve
	if n != 16 {
		t.Errorf("seeded %d prerequisites, want 16", n)
	}
}

func TestPrerequisiteIntegrity(t *testing.T) {
	if testPool == nil {
		t.Skip("integration tests skipped (-short)")
	}

	tests := []struct {
		name           string
		course, prereq string
		wantState      string // "" = accepted
	}{
		{"self prerequisite (CHECK)", "CSIE_202", "CSIE_202", "23514"},
		{"duplicate pair (primary key)", "CSIE_202", "CSIE_102", "23505"},
		{"direct cycle", "MATH_101", "MATH_102", "23514"},
		// CSIE_203 ← 202 ← 102 ← 101, so 101 ← 203 would close a 4-cycle
		{"transitive cycle", "CSIE_101", "CSIE_203", "23514"},
		{"new acyclic edge is accepted", "CSIE_303", "CSIE_301", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := addPrereqInTx(t, tt.course, tt.prereq)
			if got := sqlState(err); got != tt.wantState {
				t.Errorf("SQLSTATE = %q (err %v), want %q", got, err, tt.wantState)
			}
		})
	}
}

func TestGetPrerequisites(t *testing.T) {
	type prereqResp struct {
		Prerequisites []struct {
			CourseCode string `json:"course_code"`
			Depth      int    `json:"depth"`
			Met        *bool  `json:"met"`
		} `json:"prerequisites"`
		Unlocks []struct {
			CourseCode string `json:"course_code"`
		} `json:"unlocks"`
		AllMet *bool `json:"all_met"`
	}

	t.Run("full chain with depths, anonymous", func(t *testing.T) {
		var r prereqResp
		newClient(t).expect(http.StatusOK, "GET", "/courses/csie_203/prerequisites", nil, &r)
		got := []string{}
		for _, p := range r.Prerequisites {
			got = append(got, fmt.Sprintf("%s@%d", p.CourseCode, p.Depth))
			if p.Met != nil {
				t.Errorf("met should be null for anonymous viewers, got %v", *p.Met)
			}
		}
		want := "[CSIE_202@1 CSIE_102@2 CSIE_101@3]"
		if fmt.Sprint(got) != want || r.AllMet != nil {
			t.Errorf("chain = %v (all_met %v), want %s and null", got, r.AllMet, want)
		}
	})

	t.Run("unlocks and no prerequisites", func(t *testing.T) {
		var r prereqResp
		newClient(t).expect(http.StatusOK, "GET", "/courses/CSIE_101/prerequisites", nil, &r)
		if len(r.Prerequisites) != 0 || len(r.Unlocks) != 1 || r.Unlocks[0].CourseCode != "CSIE_102" {
			t.Errorf("CSIE_101 = %+v", r)
		}
	})

	t.Run("met flags for a logged-in student", func(t *testing.T) {
		c, _ := registered(t)
		c.expect(http.StatusCreated, "POST", "/completions",
			map[string]string{"course_code": "CSIE_101", "status": "completed"}, nil)
		c.expect(http.StatusCreated, "POST", "/completions",
			map[string]string{"course_code": "CSIE_102", "status": "in_progress"}, nil) // not completed → not met

		var r prereqResp
		c.expect(http.StatusOK, "GET", "/courses/CSIE_203/prerequisites", nil, &r)
		met := map[string]bool{}
		for _, p := range r.Prerequisites {
			met[p.CourseCode] = p.Met != nil && *p.Met
		}
		if !met["CSIE_101"] || met["CSIE_102"] || met["CSIE_202"] || r.AllMet == nil || *r.AllMet {
			t.Errorf("met = %v, all_met = %v", met, r.AllMet)
		}
	})

	t.Run("unknown course", func(t *testing.T) {
		newClient(t).expect(http.StatusNotFound, "GET", "/courses/NOPE_1/prerequisites", nil, nil)
	})
}

func TestPlanner(t *testing.T) {
	type plannerResp struct {
		Eligible []struct {
			CourseCode       string `json:"course_code"`
			HasPrerequisites bool   `json:"has_prerequisites"`
		} `json:"eligible"`
		Blocked []struct {
			CourseCode string   `json:"course_code"`
			Status     string   `json:"status"`
			Missing    []string `json:"missing"`
		} `json:"blocked"`
	}
	eligibleSet := func(r plannerResp) map[string]bool {
		m := map[string]bool{}
		for _, e := range r.Eligible {
			m[e.CourseCode] = e.HasPrerequisites
		}
		return m
	}

	newClient(t).expect(http.StatusUnauthorized, "GET", "/planner", nil, nil)

	c, _ := registered(t)
	var r plannerResp
	c.expect(http.StatusOK, "GET", "/planner", nil, &r)
	if len(r.Eligible) != 0 || len(r.Blocked) != 0 {
		t.Errorf("no enrollments should mean an empty planner, got %+v", r)
	}

	c.expect(http.StatusCreated, "POST", "/enrollments", map[string]string{"program_id": "CSIE_FUND"}, nil)
	c.expect(http.StatusCreated, "POST", "/enrollments", map[string]string{"program_id": "CSIE_CORE1"}, nil)

	t.Run("fresh student", func(t *testing.T) {
		c.expect(http.StatusOK, "GET", "/planner", nil, &r)
		e := eligibleSet(r)
		_, has101 := e["CSIE_101"]
		_, has102 := e["CSIE_102"]
		_, hasCalc2 := e["MATH_102"]
		if !has101 || has102 || hasCalc2 {
			t.Errorf("eligible = %v; want CSIE_101 but not CSIE_102 / MATH_102", e)
		}
	})

	t.Run("completing a prerequisite unlocks the next course", func(t *testing.T) {
		c.expect(http.StatusCreated, "POST", "/completions",
			map[string]string{"course_code": "CSIE_101", "status": "completed"}, nil)
		c.expect(http.StatusCreated, "POST", "/completions",
			map[string]string{"course_code": "MATH_101", "status": "in_progress"}, nil)
		c.expect(http.StatusOK, "GET", "/planner", nil, &r)
		e := eligibleSet(r)
		unlocked, has102 := e["CSIE_102"]
		_, has101 := e["CSIE_101"]
		_, hasCalc1 := e["MATH_101"]
		_, hasCalc2 := e["MATH_102"]
		if !has102 || !unlocked || has101 || hasCalc1 || hasCalc2 {
			t.Errorf("eligible = %v; want CSIE_102 (unlocked), not done/in-progress courses or MATH_102", e)
		}
	})

	t.Run("planned course with unmet prerequisite is blocked", func(t *testing.T) {
		c.expect(http.StatusCreated, "POST", "/completions",
			map[string]string{"course_code": "CSIE_203", "status": "planned"}, nil)
		c.expect(http.StatusOK, "GET", "/planner", nil, &r)
		if len(r.Blocked) != 1 || r.Blocked[0].CourseCode != "CSIE_203" ||
			r.Blocked[0].Status != "planned" || fmt.Sprint(r.Blocked[0].Missing) != "[CSIE_202]" {
			t.Errorf("blocked = %+v", r.Blocked)
		}
	})

	t.Run("equivalent course counts as done", func(t *testing.T) {
		b, _ := registered(t)
		b.expect(http.StatusCreated, "POST", "/enrollments", map[string]string{"program_id": "BM_TRACK_SCD"}, nil)
		// BM_E203 has no prerequisites, so only equivalence can exclude it:
		// it is the Supply Chain twin of BM_E114 (Business Logistics Management)
		b.expect(http.StatusOK, "GET", "/planner", nil, &r)
		if _, ok := eligibleSet(r)["BM_E203"]; !ok {
			t.Fatal("BM_E203 should be eligible before its twin is completed")
		}
		b.expect(http.StatusCreated, "POST", "/completions",
			map[string]string{"course_code": "BM_E114", "status": "completed"}, nil)
		b.expect(http.StatusOK, "GET", "/planner", nil, &r)
		if _, ok := eligibleSet(r)["BM_E203"]; ok {
			t.Error("BM_E203 is effectively completed via BM_E114 and must not be suggested")
		}
		if _, ok := eligibleSet(r)["BM_E202"]; !ok {
			t.Error("BM_E202 has no prerequisites and should be eligible")
		}
	})
}
