// Reposts: sharing another post on the board, with an optional comment.
package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// Repost shares a post. Reposting a repost shares its original, so reposts
// never chain. The repost goes in the original's category unless another
// is given. A student has one live repost per original (409 otherwise);
// deleting it with DELETE /posts/{id} undoes it.
// POST /api/v1/posts/{id}/repost
// Body (all optional): {"body": "my comment", "category_id": 2, "is_anonymous": false}
func (h *PostHandler) Repost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	postID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post ID")
		return
	}

	var req struct {
		Body        string `json:"body"`
		CategoryID  *int   `json:"category_id"`
		IsAnonymous bool   `json:"is_anonymous"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	body := strings.TrimSpace(req.Body)
	if len(body) > maxBodyLen {
		respondError(w, http.StatusBadRequest, "comment is too long")
		return
	}

	// Resolve the original: the post itself, or what it reposts. Both must be live.
	ctx := r.Context()
	var originalID, categoryID int
	err = h.DB.QueryRow(ctx,
		`SELECT o.post_id, o.category_id
		 FROM post p
		 JOIN post o ON o.post_id = COALESCE(p.repost_of_id, p.post_id)
		 WHERE p.post_id = $1 AND p.is_deleted = false AND o.is_deleted = false`,
		postID).Scan(&originalID, &categoryID)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "post not found")
		return
	}
	if err != nil {
		log.Printf("ERROR finding post to repost: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to repost")
		return
	}
	if req.CategoryID != nil {
		categoryID = *req.CategoryID
	}

	tx, err := h.DB.Begin(ctx)
	if err != nil {
		log.Printf("ERROR starting repost transaction: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to repost")
		return
	}
	defer tx.Rollback(ctx) // no-op after Commit

	var repostID int
	err = tx.QueryRow(ctx,
		`INSERT INTO post (user_id, category_id, title, body, is_anonymous, repost_of_id)
		 VALUES ($1, $2, '', $3, $4, $5)
		 RETURNING post_id`,
		userID, categoryID, body, req.IsAnonymous, originalID).Scan(&repostID)
	if isUniqueViolation(err) {
		respondError(w, http.StatusConflict, "you already reposted this")
		return
	}
	if isForeignKeyViolation(err) {
		respondError(w, http.StatusBadRequest, "unknown category_id")
		return
	}
	if err != nil {
		log.Printf("ERROR creating repost: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to repost")
		return
	}
	if err := syncHashtags(ctx, tx, repostID, body); err != nil {
		log.Printf("ERROR tagging repost: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to repost")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		log.Printf("ERROR committing repost: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to repost")
		return
	}

	h.respondPost(w, r, http.StatusCreated, repostID, userID)
}

// Unrepost deletes the viewer's repost of a post (or of a repost's original).
// DELETE /api/v1/posts/{id}/repost
func (h *PostHandler) Unrepost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	postID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post ID")
		return
	}

	tag, err := h.DB.Exec(r.Context(),
		`UPDATE post SET is_deleted = true, updated_at = NOW()
		 WHERE user_id = $1 AND is_deleted = false
		   AND repost_of_id = (SELECT COALESCE(repost_of_id, post_id) FROM post WHERE post_id = $2)`,
		userID, postID)
	if err != nil {
		log.Printf("ERROR undoing repost: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to undo repost")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "you haven't reposted this")
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "repost removed"})
}
