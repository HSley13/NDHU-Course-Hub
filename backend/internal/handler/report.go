// Content moderation report handlers.
//
// Same polymorphic pattern as votes:
//
//	target_type  = 'post' | 'comment' | 'review'   (report_target_enum)
//	target_id    = the ID of the target row
//
// Reports help surface problematic content for moderation.
// A user can have only one pending report per target (checked here, since
// the schema has no unique constraint for it). The report includes a
// reason category and an optional description.
package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ReportHandler holds the DB pool for report endpoints.
type ReportHandler struct {
	DB *pgxpool.Pool
}

// validReportReasons mirrors report_reason_enum in docs/schema.sql.
var validReportReasons = map[string]bool{
	"spam": true, "harassment": true, "inappropriate_content": true,
	"misinformation": true, "off_topic": true, "other": true,
}

const reportReturning = `RETURNING report_id, reporter_id, target_type, target_id,
	reason, description, status, created_at, resolved_at`

func scanReport(row pgx.Row) (model.Report, error) {
	var rpt model.Report
	err := row.Scan(
		&rpt.ReportID, &rpt.ReporterID, &rpt.TargetType, &rpt.TargetID,
		&rpt.Reason, &rpt.Description, &rpt.Status, &rpt.CreatedAt, &rpt.ResolvedAt,
	)
	return rpt, err
}

// CreateReport submits a report on a post, comment, or review.
// POST /api/v1/reports
// Body: {"target_type": "post", "target_id": 42, "reason": "spam", "description": "..."}
func (h *ReportHandler) CreateReport(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req struct {
		TargetType  string  `json:"target_type"`
		TargetID    int     `json:"target_id"`
		Reason      string  `json:"reason"`
		Description *string `json:"description"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	// Validate target_type
	if req.TargetType != "post" && req.TargetType != "comment" && req.TargetType != "review" {
		respondError(w, http.StatusBadRequest, "target_type must be post, comment, or review")
		return
	}
	if !validReportReasons[req.Reason] {
		respondError(w, http.StatusBadRequest,
			"reason must be spam, harassment, inappropriate_content, misinformation, off_topic, or other")
		return
	}
	if req.Description != nil && len(*req.Description) > maxBodyLen {
		respondError(w, http.StatusBadRequest, "description is too long")
		return
	}

	exists, err := targetExists(r.Context(), h.DB, req.TargetType, req.TargetID)
	if err != nil {
		log.Printf("ERROR checking report target: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to submit report")
		return
	}
	if !exists {
		respondError(w, http.StatusNotFound, req.TargetType+" not found")
		return
	}

	// INSERT ... WHERE NOT EXISTS skips the insert if this user already
	// has a pending report on the same target.
	report, err := scanReport(h.DB.QueryRow(
		r.Context(),
		`INSERT INTO report (reporter_id, target_type, target_id, reason, description)
		 SELECT $1, $2, $3, $4, $5
		 WHERE NOT EXISTS (
		     SELECT 1 FROM report
		     WHERE reporter_id = $1 AND target_type = $2 AND target_id = $3
		       AND status = 'pending')
		 `+reportReturning,
		userID, req.TargetType, req.TargetID, req.Reason, req.Description,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusConflict, "you already reported this content")
		return
	}
	if err != nil {
		log.Printf("ERROR creating report: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to submit report")
		return
	}

	respondJSON(w, http.StatusCreated, report)
}

// ListReports returns the reports filed by the current user.
// GET /api/v1/reports?status=pending
//
// Users only see their own reports — otherwise anyone could see who
// reported whom. Moderators work from the aggregated queue instead
// (GET /moderation/reports), which leaves out reporter identities.
func (h *ReportHandler) ListReports(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	query := `SELECT report_id, reporter_id, target_type, target_id,
	                 reason, description, status, created_at, resolved_at
	          FROM report
	          WHERE reporter_id = $1`
	args := []interface{}{userID}

	if status := r.URL.Query().Get("status"); status != "" {
		query += ` AND status::text = $2`
		args = append(args, status)
	}

	query += ` ORDER BY created_at DESC`

	rows, err := h.DB.Query(r.Context(), query, args...)
	if err != nil {
		log.Printf("ERROR listing reports: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch reports")
		return
	}
	defer rows.Close()

	reports := []model.Report{}
	for rows.Next() {
		rpt, err := scanReport(rows)
		if err != nil {
			log.Printf("ERROR scanning report: %v", err)
			continue
		}
		reports = append(reports, rpt)
	}

	respondJSON(w, http.StatusOK, reports)
}
