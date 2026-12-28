package handler

import (
	"testing"

	"github.com/HSley13/ndhu-student-hub/internal/model"
)

func TestComputeProgress(t *testing.T) {
	tests := []struct {
		name            string
		requiredCredits int
		total, earned   int
		wantTarget      int
		wantRemaining   int
		wantPercent     float64
	}{
		{"fixed requirement", 23, 23, 6, 23, 17, 6.0 / 23 * 100},
		{"no fixed requirement uses total", 0, 40, 10, 40, 30, 25},
		{"elective track capped at 100", 21, 60, 30, 21, 0, 100},
		{"empty program", 0, 0, 0, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pr := model.ProgramProgress{TotalCredits: tt.total, EarnedCredits: tt.earned}
			computeProgress(&pr, tt.requiredCredits)
			if pr.TargetCredits != tt.wantTarget || pr.RemainingCredits != tt.wantRemaining ||
				pr.ProgressPercent != tt.wantPercent {
				t.Errorf("got target=%d remaining=%d percent=%.2f, want %d %d %.2f",
					pr.TargetCredits, pr.RemainingCredits, pr.ProgressPercent,
					tt.wantTarget, tt.wantRemaining, tt.wantPercent)
			}
		})
	}
}
