// Likes (♥) on posts and comments.
//
// content_like is polymorphic like report:
//
//	target_type  = 'post' | 'comment'   (like_target_enum)
//	target_id    = the ID of the target row
//
// Liking uses PUT so repeating it is harmless; the composite primary key
// (user_id, target_type, target_id) allows one like per user per target.
// Both endpoints return the target's new like count so the UI can update.
package handler

import (
	"log"
	"net/http"
	"strconv"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LikeHandler holds the DB pool for like endpoints.
type LikeHandler struct {
	DB *pgxpool.Pool
}

// likeTarget reads {type}/{id} from the URL, writing a 400 if invalid.
func likeTarget(w http.ResponseWriter, r *http.Request) (string, int, bool) {
	targetType := chi.URLParam(r, "type")
	if targetType != "post" && targetType != "comment" {
		respondError(w, http.StatusBadRequest, "can only like a post or comment")
		return "", 0, false
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid ID")
		return "", 0, false
	}
	return targetType, id, true
}

func (h *LikeHandler) respondCount(w http.ResponseWriter, r *http.Request, status int, targetType string, id int, liked bool) {
	var count int
	if err := h.DB.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM content_like WHERE target_type = $1 AND target_id = $2`,
		targetType, id).Scan(&count); err != nil {
		log.Printf("ERROR counting likes: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to count likes")
		return
	}
	respondJSON(w, status, map[string]interface{}{"liked": liked, "like_count": count})
}

// Like likes a post or comment.
// PUT /api/v1/likes/{type}/{id} → 201 when new, 200 when already liked
func (h *LikeHandler) Like(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	targetType, id, ok := likeTarget(w, r)
	if !ok {
		return
	}

	exists, err := targetExists(r.Context(), h.DB, targetType, id)
	if err != nil {
		log.Printf("ERROR checking like target: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to like")
		return
	}
	if !exists {
		respondError(w, http.StatusNotFound, targetType+" not found")
		return
	}

	tag, err := h.DB.Exec(r.Context(),
		`INSERT INTO content_like (user_id, target_type, target_id) VALUES ($1, $2, $3)
		 ON CONFLICT DO NOTHING`,
		userID, targetType, id)
	if err != nil {
		log.Printf("ERROR liking: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to like")
		return
	}

	status := http.StatusOK
	if tag.RowsAffected() == 1 {
		status = http.StatusCreated
	}
	h.respondCount(w, r, status, targetType, id, true)
}

// Unlike removes the viewer's like.
// DELETE /api/v1/likes/{type}/{id} → 404 when it wasn't liked
func (h *LikeHandler) Unlike(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	targetType, id, ok := likeTarget(w, r)
	if !ok {
		return
	}

	tag, err := h.DB.Exec(r.Context(),
		`DELETE FROM content_like WHERE user_id = $1 AND target_type = $2 AND target_id = $3`,
		userID, targetType, id)
	if err != nil {
		log.Printf("ERROR unliking: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to unlike")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "not liked")
		return
	}
	h.respondCount(w, r, http.StatusOK, targetType, id, false)
}
