// Moderation: the report queue and moderator decisions.
//
// Reports are grouped by target, so a post reported five times is one item
// in the queue with report_count = 5. A decision closes every pending
// report on that target at once:
//
//	remove  → hide the content and mark the reports 'resolved'
//	dismiss → keep the content and mark the reports 'dismissed'
//
// Only users with is_moderator reach these handlers (RequireModerator).
package handler

import (
	"log"
	"net/http"
	"time"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ModerationHandler holds the DB pool for moderation endpoints.
type ModerationHandler struct {
	DB *pgxpool.Pool
}

// QueueItem is one reported piece of content with its pending reports
// aggregated. Moderators see the real author even of anonymous content.
type QueueItem struct {
	TargetType    string    `json:"target_type"`
	TargetID      int       `json:"target_id"`
	ReportCount   int       `json:"report_count"`
	Reasons       []string  `json:"reasons"` // distinct, sorted
	Notes         []string  `json:"notes"`   // non-empty descriptions, oldest first
	FirstReported time.Time `json:"first_reported"`
	LastReported  time.Time `json:"last_reported"`
	Title         *string   `json:"title"`       // post title (the parent post's for comments)
	Body          *string   `json:"body"`        // the reported text itself
	PostID        *int      `json:"post_id"`     // where a post/comment can be seen
	CourseCode    *string   `json:"course_code"` // where a review can be seen
	Author        *string   `json:"author"`      // username
	IsAnonymous   bool      `json:"is_anonymous"`
	Removed       bool      `json:"removed"` // already deleted (by its author or with its post)
}

// The queue aggregates pending reports per target (GROUP BY with
// array_agg), then LEFT JOINs each kind of target — only the join matching
// target_type can produce a row, so COALESCE picks the right columns.
const queueQuery = `
WITH pending AS (
    SELECT target_type, target_id,
           COUNT(*)                                               AS report_count,
           array_agg(DISTINCT reason::text ORDER BY reason::text) AS reasons,
           array_remove(array_agg(NULLIF(btrim(description), '') ORDER BY created_at), NULL) AS notes,
           MIN(created_at)                                        AS first_reported,
           MAX(created_at)                                        AS last_reported
    FROM report
    WHERE status = 'pending'
    GROUP BY target_type, target_id
)
SELECT p.target_type::text, p.target_id, p.report_count, p.reasons, p.notes,
       p.first_reported, p.last_reported,
       COALESCE(po.title, cpo.title),
       COALESCE(po.body, cm.body, rv.body),
       COALESCE(po.post_id, cm.post_id),
       rc.course_code,
       u.username,
       COALESCE(po.is_anonymous, cm.is_anonymous, rv.is_anonymous, FALSE),
       CASE p.target_type
           WHEN 'post'    THEN po.post_id IS NULL OR po.is_deleted
           WHEN 'comment' THEN cm.comment_id IS NULL OR cm.is_deleted OR cpo.is_deleted
           ELSE rv.review_id IS NULL
       END AS removed
FROM pending p
LEFT JOIN post po          ON p.target_type = 'post'    AND po.post_id = p.target_id
LEFT JOIN comment cm       ON p.target_type = 'comment' AND cm.comment_id = p.target_id
LEFT JOIN post cpo         ON cpo.post_id = cm.post_id
LEFT JOIN course_review rv ON p.target_type = 'review'  AND rv.review_id = p.target_id
LEFT JOIN course rc        ON rc.course_id = rv.course_id
LEFT JOIN "user" u         ON u.user_id = COALESCE(po.user_id, cm.user_id, rv.user_id)
ORDER BY removed, p.report_count DESC, p.first_reported`

// ListQueue returns reported content awaiting a decision, most-reported
// first; content that is already gone sinks to the bottom.
// GET /api/v1/moderation/reports
func (h *ModerationHandler) ListQueue(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), queueQuery)
	if err != nil {
		log.Printf("ERROR listing moderation queue: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch reports")
		return
	}
	defer rows.Close()

	items := []QueueItem{}
	for rows.Next() {
		var it QueueItem
		if err := rows.Scan(
			&it.TargetType, &it.TargetID, &it.ReportCount, &it.Reasons, &it.Notes,
			&it.FirstReported, &it.LastReported,
			&it.Title, &it.Body, &it.PostID, &it.CourseCode, &it.Author, &it.IsAnonymous, &it.Removed,
		); err != nil {
			log.Printf("ERROR scanning moderation item: %v", err)
			respondError(w, http.StatusInternalServerError, "failed to fetch reports")
			return
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		log.Printf("ERROR iterating moderation queue: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch reports")
		return
	}

	respondJSON(w, http.StatusOK, items)
}

// removeQueries hides each kind of target. Reviews have no soft delete.
var removeQueries = map[string]string{
	"post":    `UPDATE post SET is_deleted = true, updated_at = NOW() WHERE post_id = $1`,
	"comment": `UPDATE comment SET is_deleted = true, updated_at = NOW() WHERE comment_id = $1`,
	"review":  `DELETE FROM course_review WHERE review_id = $1`,
}

// Decide closes all pending reports on one target.
// POST /api/v1/moderation/decisions
// Body: {"target_type": "post", "target_id": 42, "action": "remove" | "dismiss"}
//
// Closing the reports and removing the content happen in one transaction.
// The UPDATE locks the pending rows, so if two moderators decide at once
// the second finds nothing pending and gets 404 instead of acting twice.
func (h *ModerationHandler) Decide(w http.ResponseWriter, r *http.Request) {
	moderatorID := middleware.GetUserID(r.Context())

	var req struct {
		TargetType string `json:"target_type"`
		TargetID   int    `json:"target_id"`
		Action     string `json:"action"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	removeQuery, ok := removeQueries[req.TargetType]
	if !ok {
		respondError(w, http.StatusBadRequest, "target_type must be post, comment, or review")
		return
	}
	status := map[string]string{"remove": "resolved", "dismiss": "dismissed"}[req.Action]
	if status == "" {
		respondError(w, http.StatusBadRequest, "action must be remove or dismiss")
		return
	}

	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		log.Printf("ERROR starting moderation transaction: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to apply decision")
		return
	}
	defer tx.Rollback(ctx) // no-op after Commit

	tag, err := tx.Exec(ctx,
		`UPDATE report SET status = $3, resolved_at = NOW(), resolved_by = $4
		 WHERE target_type = $1 AND target_id = $2 AND status = 'pending'`,
		req.TargetType, req.TargetID, status, moderatorID)
	if err != nil {
		log.Printf("ERROR closing reports: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to apply decision")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "no pending reports for this content")
		return
	}

	if req.Action == "remove" {
		if _, err := tx.Exec(ctx, removeQuery, req.TargetID); err != nil {
			log.Printf("ERROR removing reported %s: %v", req.TargetType, err)
			respondError(w, http.StatusInternalServerError, "failed to apply decision")
			return
		}
	}

	if err := tx.Commit(ctx); err != nil {
		log.Printf("ERROR committing moderation decision: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to apply decision")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status":         status,
		"reports_closed": tag.RowsAffected(),
	})
}
