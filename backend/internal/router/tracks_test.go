package router

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"
)

// student registers a client whose student ID has the given entry year
// (民國) and department code, e.g. student(t, 113, "21") for CSIE.
func student(t *testing.T, entryYear int, deptCode string) *client {
	t.Helper()
	userSeq++
	c := newClient(t)
	c.expect(http.StatusCreated, "POST", "/auth/register", map[string]interface{}{
		"email":    fmt.Sprintf("4%03d%s%d%02d@gms.ndhu.edu.tw", entryYear, deptCode, userSeq/100%10, userSeq%100),
		"username": fmt.Sprintf("track%d", userSeq),
		"password": "correct-horse",
	}, nil)
	return c
}

func enroll(c *client, programID string) (int, string) {
	var res map[string]interface{}
	status := c.do("POST", "/enrollments", map[string]string{"program_id": programID}, &res)
	msg, _ := res["error"].(string)
	return status, msg
}

func TestCoreProgramsWithoutATrack(t *testing.T) {
	c := student(t, 115, "21") // first-year CSIE student

	var res struct {
		Added []string `json:"added"`
	}
	c.expect(http.StatusOK, "POST", "/enrollments/core", nil, &res)
	sort.Strings(res.Added)
	if strings.Join(res.Added, ",") != "CSIE_CORE1,CSIE_CORE2,CSIE_FUND" {
		t.Errorf("added = %v, want only the 3 required CSIE programs (no track)", res.Added)
	}
	// Repeating it is harmless
	c.expect(http.StatusOK, "POST", "/enrollments/core", nil, &res)
	if len(res.Added) != 0 {
		t.Errorf("second call added %v", res.Added)
	}

	// Without a known department there is nothing to enroll in
	other, _ := registered(t) // department code 99
	other.expect(http.StatusBadRequest, "POST", "/enrollments/core", nil, nil)
	newClient(t).expect(http.StatusUnauthorized, "POST", "/enrollments/core", nil, nil)
}

func TestTrackRules(t *testing.T) {
	t.Run("113 cohort chooses one of the two older CSIE tracks", func(t *testing.T) {
		c := student(t, 113, "21")
		if s, _ := enroll(c, "CSIE_ELEC_MIC"); s != http.StatusCreated {
			t.Fatalf("MIC: status %d", s)
		}
		if s, msg := enroll(c, "CSIE_ELEC_NS"); s != http.StatusConflict || !strings.Contains(msg, "already following") {
			t.Errorf("second track: %d %q", s, msg)
		}
		if s, msg := enroll(c, "CSIE_ELEC_ITIS"); s != http.StatusConflict || !strings.Contains(msg, "not offered") {
			t.Errorf("114+ track for a 113 student: %d %q", s, msg)
		}

		// Switching: leave the first track, then the other one is allowed
		var list []map[string]interface{}
		c.expect(http.StatusOK, "GET", "/enrollments", nil, &list)
		c.expect(http.StatusOK, "DELETE", fmt.Sprintf("/enrollments/%d", int(list[0]["enrollment_id"].(float64))), nil, nil)
		if s, msg := enroll(c, "CSIE_ELEC_NS"); s != http.StatusCreated {
			t.Errorf("after leaving MIC, NS: %d %q", s, msg)
		}
	})

	t.Run("114 and later only get the new track", func(t *testing.T) {
		for _, year := range []int{114, 115} {
			c := student(t, year, "21")
			if s, msg := enroll(c, "CSIE_ELEC_MIC"); s != http.StatusConflict || !strings.Contains(msg, "not offered") {
				t.Errorf("%d MIC: %d %q", year, s, msg)
			}
			if s, msg := enroll(c, "CSIE_ELEC_ITIS"); s != http.StatusCreated {
				t.Errorf("%d ITIS: %d %q", year, s, msg)
			}
		}
	})

	t.Run("one track per department, any cohort", func(t *testing.T) {
		c := student(t, 112, "32") // BM
		if s, _ := enroll(c, "BM_TRACK_SM"); s != http.StatusCreated {
			t.Fatalf("SM: %d", s)
		}
		if s, _ := enroll(c, "BM_TRACK_SCD"); s != http.StatusConflict {
			t.Errorf("SCD after SM: %d, want 409", s)
		}
		// A track in another department (e.g. as a minor) is separate
		if s, msg := enroll(c, "FIN_TRACK_FIN"); s != http.StatusCreated {
			t.Errorf("FIN track for a BM student: %d %q", s, msg)
		}
		// Required programs are never limited
		if s, _ := enroll(c, "BM_REQUIRED"); s != http.StatusCreated {
			t.Errorf("BM_REQUIRED: %d", s)
		}
	})
}
