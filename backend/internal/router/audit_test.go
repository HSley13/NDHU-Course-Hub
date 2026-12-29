package router

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

type auditResp struct {
	Programs []struct {
		ProgramID        string `json:"program_id"`
		Status           string `json:"status"`
		EarnedCredits    int    `json:"earned_credits"`
		TargetCredits    int    `json:"target_credits"`
		RemainingCredits int    `json:"remaining_credits"`
		MissingRequired  []struct {
			CourseCode string `json:"course_code"`
		} `json:"missing_required"`
		InProgress []struct {
			CourseCode string `json:"course_code"`
		} `json:"in_progress"`
	} `json:"programs"`
	SharedCourses []struct {
		CourseCodes []string `json:"course_codes"`
		ProgramIDs  []string `json:"program_ids"`
		Credits     int      `json:"credits"`
		Completed   bool     `json:"completed"`
	} `json:"shared_courses"`
	Summary struct {
		Programs              int `json:"programs"`
		Complete              int `json:"complete"`
		DistinctCreditsEarned int `json:"distinct_credits_earned"`
	} `json:"summary"`
}

func codes(list []struct {
	CourseCode string `json:"course_code"`
}) []string {
	out := []string{}
	for _, c := range list {
		out = append(out, c.CourseCode)
	}
	return out
}

func complete(c *client, statusByCode map[string]string) {
	for code, status := range statusByCode {
		c.expect(http.StatusCreated, "POST", "/completions",
			map[string]string{"course_code": code, "status": status}, nil)
	}
}

func TestAudit(t *testing.T) {
	newClient(t).expect(http.StatusUnauthorized, "GET", "/audit", nil, nil)

	t.Run("no enrollments", func(t *testing.T) {
		c, _ := registered(t)
		var r auditResp
		c.expect(http.StatusOK, "GET", "/audit", nil, &r)
		if len(r.Programs) != 0 || len(r.SharedCourses) != 0 || r.Summary.Programs != 0 {
			t.Errorf("empty audit = %+v", r)
		}
	})

	t.Run("missing required courses and in-progress ones", func(t *testing.T) {
		c, _ := registered(t)
		c.expect(http.StatusCreated, "POST", "/enrollments", map[string]string{"program_id": "CSIE_CORE2"}, nil)
		// CSIE_CORE2 has 8 required courses
		complete(c, map[string]string{
			"MATH_301": "completed", "CSIE_301": "completed", "CSIE_302": "completed",
			"CSIE_303": "completed", "CSIE_304": "completed", "CSIE_305": "in_progress",
		})
		var r auditResp
		c.expect(http.StatusOK, "GET", "/audit", nil, &r)
		if len(r.Programs) != 1 {
			t.Fatalf("programs = %+v", r.Programs)
		}
		p := r.Programs[0]
		if got := fmt.Sprint(codes(p.MissingRequired)); got != "[CSIE_305 CSIE_401 CSIE_402]" {
			t.Errorf("missing_required = %s", got)
		}
		if got := fmt.Sprint(codes(p.InProgress)); got != "[CSIE_305]" {
			t.Errorf("in_progress = %s", got)
		}
		if p.Status != "incomplete" || p.EarnedCredits != 15 || r.Summary.DistinctCreditsEarned != 15 {
			t.Errorf("status=%s earned=%d distinct=%d", p.Status, p.EarnedCredits, r.Summary.DistinctCreditsEarned)
		}
	})

	t.Run("a finished program is complete", func(t *testing.T) {
		c, _ := registered(t)
		c.expect(http.StatusCreated, "POST", "/enrollments", map[string]string{"program_id": "CSIE_FUND"}, nil)
		all := map[string]string{}
		for _, code := range []string{"MATH_101", "MATH_102", "PHYS_101", "PHYS_102", "PHYS_101L",
			"PHYS_102L", "CSIE_101", "MATH_201", "CSIE_100"} {
			all[code] = "completed"
		}
		complete(c, all)
		var r auditResp
		c.expect(http.StatusOK, "GET", "/audit", nil, &r)
		p := r.Programs[0]
		if p.Status != "complete" || len(p.MissingRequired) != 0 || p.RemainingCredits != 0 || r.Summary.Complete != 1 {
			t.Errorf("finished program audit = %+v / summary %+v", p, r.Summary)
		}
	})

	t.Run("shared courses across two tracks count once", func(t *testing.T) {
		// Students now follow one track per department, but enrollments made
		// before that rule may hold two. Create such legacy data directly,
		// with triggers off for this transaction only.
		c, user := registered(t)
		ctx := context.Background()
		tx, err := testPool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `SET LOCAL session_replication_role = replica`); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO user_enrollment (user_id, program_id) VALUES ($1, 'BM_TRACK_SM'), ($1, 'BM_TRACK_SCD')`,
			int(user["user_id"].(float64))); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		// BM_E111 ≡ BM_E201 (3 credits) counts in both tracks; BM_E205 is SCD only
		complete(c, map[string]string{"BM_E111": "completed", "BM_E205": "completed"})

		var r auditResp
		c.expect(http.StatusOK, "GET", "/audit", nil, &r)
		// The two BM tracks list 11 courses in common (see course_equivalence)
		if len(r.SharedCourses) != 11 {
			t.Errorf("shared courses = %d, want 11", len(r.SharedCourses))
		}
		var stats *struct {
			CourseCodes []string `json:"course_codes"`
			ProgramIDs  []string `json:"program_ids"`
			Credits     int      `json:"credits"`
			Completed   bool     `json:"completed"`
		}
		for i := range r.SharedCourses {
			if fmt.Sprint(r.SharedCourses[i].CourseCodes) == "[BM_E111 BM_E201]" {
				stats = &r.SharedCourses[i]
			}
		}
		if stats == nil || !stats.Completed || fmt.Sprint(stats.ProgramIDs) != "[BM_TRACK_SCD BM_TRACK_SM]" {
			t.Errorf("Statistics II shared entry = %+v", stats)
		}
		// Per program: SM earns 3 (E111), SCD earns 6 (E201 via E111 + E205).
		// Across programs the twin counts once: 3 + 3 = 6, not 9.
		earned := map[string]int{}
		for _, p := range r.Programs {
			earned[p.ProgramID] = p.EarnedCredits
		}
		if earned["BM_TRACK_SM"] != 3 || earned["BM_TRACK_SCD"] != 6 || r.Summary.DistinctCreditsEarned != 6 {
			t.Errorf("earned = %v, distinct = %d, want SM 3, SCD 6, distinct 6", earned, r.Summary.DistinctCreditsEarned)
		}
	})
}
