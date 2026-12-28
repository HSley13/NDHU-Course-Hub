// Polymorphic vote handlers — upvote/downvote on posts and comments.
//
// The vote table uses a polymorphic pattern:
//
//	target_type  = 'post' | 'comment'   (vote_target_enum)
//	target_id    = the ID of the target row
//
// This avoids creating separate vote tables for each target type
// (post_vote, comment_vote). The unique constraint
// (user_id, target_type, target_id) ensures one vote per user per target.
//
// Semantics:
//   - POST with no existing vote      → create (201)
//   - POST with the opposite value    → flip (200)
//   - POST with the same value again  → 409 Conflict
//   - DELETE /votes/{id}              → remove your vote
package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// VoteHandler holds the DB pool for vote endpoints.
type VoteHandler struct {
	DB *pgxpool.Pool
}

func validVoteTarget(t string) bool {
	return t == "post" || t == "comment"
}

// CastVote creates or flips a vote.
// POST /api/v1/votes
// Body: {"target_type": "post", "target_id": 42, "value": 1}
//
// value must be 1 (upvote) or -1 (downvote).
func (h *VoteHandler) CastVote(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req struct {
		TargetType string `json:"target_type"`
		TargetID   int    `json:"target_id"`
		Value      int    `json:"value"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	// Validate target_type matches the PostgreSQL ENUM
	if !validVoteTarget(req.TargetType) {
		respondError(w, http.StatusBadRequest, "target_type must be post or comment")
		return
	}
	if req.Value != 1 && req.Value != -1 {
		respondError(w, http.StatusBadRequest, "value must be 1 (upvote) or -1 (downvote)")
		return
	}

	exists, err := targetExists(r.Context(), h.DB, req.TargetType, req.TargetID)
	if err != nil {
		log.Printf("ERROR checking vote target: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to cast vote")
		return
	}
	if !exists {
		respondError(w, http.StatusNotFound, req.TargetType+" not found")
		return
	}

	// One atomic upsert instead of select-then-write (which races):
	//   - no row         → INSERT, xmax = 0 → "created"
	//   - opposite value → DO UPDATE fires   → "flipped"
	//   - same value     → WHERE blocks the update, no row returned → 409
	var v model.Vote
	var created bool
	err = h.DB.QueryRow(
		r.Context(),
		`INSERT INTO vote (user_id, target_type, target_id, vote_value)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, target_type, target_id)
		 DO UPDATE SET vote_value = EXCLUDED.vote_value, created_at = NOW()
		 WHERE vote.vote_value <> EXCLUDED.vote_value
		 RETURNING vote_id, user_id, target_type, target_id, vote_value, created_at,
		           (xmax = 0) AS created`,
		userID, req.TargetType, req.TargetID, req.Value,
	).Scan(&v.VoteID, &v.UserID, &v.TargetType, &v.TargetID, &v.Value, &v.CreatedAt, &created)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusConflict, "you already voted this way")
		return
	}
	if err != nil {
		log.Printf("ERROR casting vote: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to cast vote")
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	respondJSON(w, status, v)
}

// DeleteVote removes one of the current user's votes.
// DELETE /api/v1/votes/{id}
func (h *VoteHandler) DeleteVote(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	voteID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid vote ID")
		return
	}

	tag, err := h.DB.Exec(r.Context(),
		`DELETE FROM vote WHERE vote_id = $1 AND user_id = $2`,
		voteID, userID,
	)
	if err != nil {
		log.Printf("ERROR deleting vote: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to remove vote")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "vote not found or not yours")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "vote removed"})
}

// GetVoteSummary returns the net score and the current user's vote for a target.
// GET /api/v1/votes?target_type=post&target_id=42
//
// Returns:
//
//	{ "upvotes": 10, "downvotes": 3, "net_score": 7, "user_vote": 1, "user_vote_id": 5 }
//
// user_vote is 0 and user_vote_id null if the user hasn't voted (or isn't logged in).
func (h *VoteHandler) GetVoteSummary(w http.ResponseWriter, r *http.Request) {
	targetType := r.URL.Query().Get("target_type")
	targetID, err := strconv.Atoi(r.URL.Query().Get("target_id"))
	if !validVoteTarget(targetType) || err != nil {
		respondError(w, http.StatusBadRequest, "target_type (post|comment) and integer target_id are required")
		return
	}

	// Count upvotes and downvotes
	var upvotes, downvotes int
	err = h.DB.QueryRow(
		r.Context(),
		`SELECT
			COUNT(*) FILTER (WHERE vote_value = 1) AS upvotes,
			COUNT(*) FILTER (WHERE vote_value = -1) AS downvotes
		 FROM vote
		 WHERE target_type = $1 AND target_id = $2`,
		targetType, targetID,
	).Scan(&upvotes, &downvotes)
	if err != nil {
		log.Printf("ERROR counting votes: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch vote summary")
		return
	}

	// Check the current user's vote (if authenticated via OptionalAuth)
	userVote := 0
	var userVoteID *int
	if userID := middleware.GetUserID(r.Context()); userID != 0 {
		var id int
		if err := h.DB.QueryRow(
			r.Context(),
			`SELECT vote_id, vote_value FROM vote
			 WHERE user_id = $1 AND target_type = $2 AND target_id = $3`,
			userID, targetType, targetID,
		).Scan(&id, &userVote); err == nil {
			userVoteID = &id
		}
		// If no row found, userVote stays 0 — that's fine
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"upvotes":      upvotes,
		"downvotes":    downvotes,
		"net_score":    upvotes - downvotes,
		"user_vote":    userVote,
		"user_vote_id": userVoteID,
	})
}
