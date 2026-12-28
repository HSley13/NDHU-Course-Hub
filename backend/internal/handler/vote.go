// Polymorphic vote handlers — upvote/downvote on posts, comments, and reviews.
//
// The vote table uses a polymorphic pattern:
//   target_type  = 'post' | 'comment' | 'review'
//   target_id    = the ID of the target row
//
// This avoids creating separate vote tables for each target type
// (post_vote, comment_vote, review_vote). The unique constraint
// (user_id, target_type, target_id) ensures one vote per user per target.
//
// A "toggle" design: voting the same direction again removes the vote,
// voting the opposite direction flips it.
package handler

import (
	"context"
	"log"
	"net/http"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

// VoteHandler holds the DB pool for vote endpoints.
type VoteHandler struct {
	DB *pgxpool.Pool
}

// CastVote creates, flips, or removes a vote.
// POST /api/v1/votes
// Body: {"target_type": "post", "target_id": 42, "value": 1}
//
// value must be 1 (upvote) or -1 (downvote).
// If the user already voted the same way → remove the vote (toggle off).
// If the user voted the opposite way → flip the vote.
// If no existing vote → create a new one.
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
	if req.TargetType != "post" && req.TargetType != "comment" && req.TargetType != "review" {
		respondError(w, http.StatusBadRequest, "target_type must be post, comment, or review")
		return
	}
	if req.Value != 1 && req.Value != -1 {
		respondError(w, http.StatusBadRequest, "value must be 1 (upvote) or -1 (downvote)")
		return
	}

	// Check if the user already has a vote on this target
	var existingVoteID int
	var existingValue int
	err := h.DB.QueryRow(
		context.Background(),
		`SELECT vote_id, value FROM vote
		 WHERE user_id = $1 AND target_type = $2 AND target_id = $3`,
		userID, req.TargetType, req.TargetID,
	).Scan(&existingVoteID, &existingValue)

	if err == nil {
		// Vote exists — toggle or flip
		if existingValue == req.Value {
			// Same direction → remove the vote (toggle off)
			_, err := h.DB.Exec(
				context.Background(),
				`DELETE FROM vote WHERE vote_id = $1`,
				existingVoteID,
			)
			if err != nil {
				log.Printf("ERROR removing vote: %v", err)
				respondError(w, http.StatusInternalServerError, "failed to remove vote")
				return
			}
			respondJSON(w, http.StatusOK, map[string]interface{}{
				"message":  "vote removed",
				"vote_id":  nil,
				"value":    0,
			})
			return
		}

		// Opposite direction → flip the vote
		_, err = h.DB.Exec(
			context.Background(),
			`UPDATE vote SET value = $1 WHERE vote_id = $2`,
			req.Value, existingVoteID,
		)
		if err != nil {
			log.Printf("ERROR flipping vote: %v", err)
			respondError(w, http.StatusInternalServerError, "failed to update vote")
			return
		}
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"message":  "vote flipped",
			"vote_id":  existingVoteID,
			"value":    req.Value,
		})
		return
	}

	// No existing vote → create a new one
	var voteID int
	err = h.DB.QueryRow(
		context.Background(),
		`INSERT INTO vote (user_id, target_type, target_id, value)
		 VALUES ($1, $2, $3, $4)
		 RETURNING vote_id`,
		userID, req.TargetType, req.TargetID, req.Value,
	).Scan(&voteID)
	if err != nil {
		log.Printf("ERROR creating vote: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to cast vote")
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message":  "vote cast",
		"vote_id":  voteID,
		"value":    req.Value,
	})
}

// GetVoteSummary returns the net score and the current user's vote for a target.
// GET /api/v1/votes?target_type=post&target_id=42
//
// Returns:
//   { "upvotes": 10, "downvotes": 3, "net_score": 7, "user_vote": 1 }
// user_vote is 0 if the user hasn't voted (or isn't logged in).
func (h *VoteHandler) GetVoteSummary(w http.ResponseWriter, r *http.Request) {
	targetType := r.URL.Query().Get("target_type")
	targetID := r.URL.Query().Get("target_id")

	if targetType == "" || targetID == "" {
		respondError(w, http.StatusBadRequest, "target_type and target_id are required")
		return
	}

	// Count upvotes and downvotes
	var upvotes, downvotes int
	err := h.DB.QueryRow(
		context.Background(),
		`SELECT
			COUNT(*) FILTER (WHERE value = 1) AS upvotes,
			COUNT(*) FILTER (WHERE value = -1) AS downvotes
		 FROM vote
		 WHERE target_type = $1 AND target_id = $2`,
		targetType, targetID,
	).Scan(&upvotes, &downvotes)
	if err != nil {
		log.Printf("ERROR counting votes: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch vote summary")
		return
	}

	// Check the current user's vote (if authenticated)
	userVote := 0
	userID := middleware.GetUserID(r.Context())
	if userID != 0 {
		_ = h.DB.QueryRow(
			context.Background(),
			`SELECT value FROM vote
			 WHERE user_id = $1 AND target_type = $2 AND target_id = $3`,
			userID, targetType, targetID,
		).Scan(&userVote)
		// If no row found, userVote stays 0 — that's fine
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"upvotes":    upvotes,
		"downvotes":  downvotes,
		"net_score":  upvotes - downvotes,
		"user_vote":  userVote,
	})
}
