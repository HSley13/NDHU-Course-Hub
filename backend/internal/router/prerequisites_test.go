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
