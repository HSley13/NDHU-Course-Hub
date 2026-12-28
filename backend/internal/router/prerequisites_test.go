package router

import (
	"context"
	"errors"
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
