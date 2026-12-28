// Content moderation report handlers.
//
// Same polymorphic pattern as votes:
//   target_type  = 'post' | 'comment' | 'review'
//   target_id    = the ID of the target row
//
// Reports help surface problematic content for moderation.
// A user can report a target only once (unique constraint).
// The report includes a reason category and optional details.
package handler

import (
	"context"
	"log"
	"net/http"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ReportHandler holds the DB pool for report endpoints.
type ReportHandler struct {
	DB *pgxpool.Pool
}

// CreateReport submits a report on a post, comment, or review.
// POST /api/v1/reports
// Body: {"target_type": "post", "target_id": 42, "reason": "spam", "details": "..."}
func (h *ReportHandler) CreateReport(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req struct {
		TargetType string  `json:"target_type"`
		TargetID   int     `json:"target_id"`
		Reason     string  `json:"reason"`
		Details    *string `json:"details"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	// Validate target_type
	if req.TargetType != "post" && req.TargetType != "comment" && req.TargetType != "review" {
		respondError(w, http.StatusBadRequest, "target_type must be post, comment, or review")
		return
	}

	// Validate reason matches the report_reason_enum
	validReasons := map[string]bool{
		"spam": true, "harassment": true, "inappropriate": true,
		"misinformation": true, "other": true,
	}
	if !validReasons[req.Reason] {
		respondError(w, http.StatusBadRequest, "reason must be spam, harassment, inappropriate, misinformation, or other")
		return
	}

	var report model.Report
	err := h.DB.QueryRow(
		context.Background(),
		`INSERT INTO report (reporter_id, target_type, target_id, reason, details)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING report_id, reporter_id, target_type, target_id, reason, details, status, created_at`,
		userID, req.TargetType, req.TargetID, req.Reason, req.Details,
	).Scan(
		&report.ReportID, &report.ReporterID, &report.TargetType, &report.TargetID,
		&report.Reason, &report.Details, &report.Status, &report.CreatedAt,
	)
	if err != nil {
		if containsDuplicate(err) {
			respondError(w, http.StatusConflict, "you already reported this content")
			return
		}
		log.Printf("ERROR creating report: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to submit report")
		return
	}

	respondJSON(w, http.StatusCreated, report)
}

// ListReports returns all reports (admin-only in a real app, but for the
// term project demo we'll make it available to any authenticated user).
// GET /api/v1/reports?status=pending
func (h *ReportHandler) ListReports(w http.ResponseWriter, r *http.Request) {
	query := `SELECT report_id, reporter_id, target_type, target_id,
	                 reason, details, status, created_at
	          FROM report`
	var args []interface{}
	argIdx := 1

	if status := r.URL.Query().Get("status"); status != "" {
		query += ` WHERE status = $` + itoa(argIdx)
		args = append(args, status)
		argIdx++
	}
	_ = argIdx // suppress unused warning

	query += ` ORDER BY created_at DESC`

	rows, err := h.DB.Query(context.Background(), query, args...)
	if err != nil {
		log.Printf("ERROR listing reports: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch reports")
		return
	}
	defer rows.Close()

	var reports []model.Report
	for rows.Next() {
		var rpt model.Report
		if err := rows.Scan(
			&rpt.ReportID, &rpt.ReporterID, &rpt.TargetType, &rpt.TargetID,
			&rpt.Reason, &rpt.Details, &rpt.Status, &rpt.CreatedAt,
		); err != nil {
			log.Printf("ERROR scanning report: %v", err)
			continue
		}
		reports = append(reports, rpt)
	}

	respondJSON(w, http.StatusOK, reports)
}
