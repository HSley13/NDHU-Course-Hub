package handler

import (
	"testing"
	"time"
)

func TestStudentEmail(t *testing.T) {
	for email, want := range map[string]bool{
		"411321001@gms.ndhu.edu.tw":  true,  // bachelor, entered 113, CSIE
		"611236105@gms.ndhu.edu.tw":  true,  // master
		"811032101@gms.ndhu.edu.tw":  true,  // PhD
		"41133b101@gms.ndhu.edu.tw":  true,  // lettered department code (lowercased)
		"chen.wei@gms.ndhu.edu.tw":   false, // staff use names
		"u9901234@gms.ndhu.edu.tw":   false, // pre-100 IDs (long graduated)
		"511321001@gms.ndhu.edu.tw":  false,
		"411321001@gms.ndhu.edu.tw ": false,
		"411321001@ndhu.edu.tw":      false,
		"411321001@gms.ndhuXedu.tw":  false, // dots are literal
	} {
		if got := studentEmail.MatchString(email); got != want {
			t.Errorf("%q: got %v, want %v", email, got, want)
		}
	}
}

func TestYearOfStudy(t *testing.T) {
	dec2026 := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC) // academic year 115
	may2027 := time.Date(2027, time.May, 1, 0, 0, 0, 0, time.UTC)      // still 115
	aug2027 := time.Date(2027, time.August, 1, 0, 0, 0, 0, time.UTC)   // 116 starts
	for _, tc := range []struct {
		entry int
		now   time.Time
		want  int // 0 = nil
	}{
		{115, dec2026, 1},
		{113, dec2026, 3},
		{112, may2027, 4},
		{115, aug2027, 2},
		{116, dec2026, 0}, // not started yet
		{105, dec2026, 0}, // beyond year 6
	} {
		got := yearOfStudy(tc.entry, tc.now)
		if (got == nil && tc.want != 0) || (got != nil && *got != tc.want) {
			t.Errorf("entry %d at %s: got %v, want %d", tc.entry, tc.now.Format("2006-01"), got, tc.want)
		}
	}
}
