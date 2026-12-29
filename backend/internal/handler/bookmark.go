// Bookmarks — saved posts.
//
// bookmark is a simple M:N table keyed by (user_id, post_id). Saving uses
// PUT so repeating it is harmless: 201 the first time, 200 after.
package handler

import (
	"log"
	"net/http"
	"strconv"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BookmarkHandler holds the DB pool for bookmark endpoints.
type BookmarkHandler struct {
	DB *pgxpool.Pool
}

// SaveBookmark bookmarks a post for the current user.
// PUT /api/v1/bookmarks/{postID}
func (h *BookmarkHandler) SaveBookmark(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	postID, err := strconv.Atoi(chi.URLParam(r, "postID"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post ID")
		return
	}

	exists, err := targetExists(r.Context(), h.DB, "post", postID)
	if err != nil {
		log.Printf("ERROR checking post: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to save bookmark")
		return
	}
	if !exists {
		respondError(w, http.StatusNotFound, "post not found")
		return
	}

	tag, err := h.DB.Exec(r.Context(),
		`INSERT INTO bookmark (user_id, post_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, postID)
	if err != nil {
		log.Printf("ERROR saving bookmark: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to save bookmark")
		return
	}

	status := http.StatusOK // already bookmarked
	if tag.RowsAffected() == 1 {
		status = http.StatusCreated
	}
	respondJSON(w, status, map[string]interface{}{"post_id": postID, "is_bookmarked": true})
}

// RemoveBookmark un-saves a post. Removing a bookmark that doesn't exist is 404.
// DELETE /api/v1/bookmarks/{postID}
func (h *BookmarkHandler) RemoveBookmark(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	postID, err := strconv.Atoi(chi.URLParam(r, "postID"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post ID")
		return
	}

	tag, err := h.DB.Exec(r.Context(),
		`DELETE FROM bookmark WHERE user_id = $1 AND post_id = $2`, userID, postID)
	if err != nil {
		log.Printf("ERROR removing bookmark: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to remove bookmark")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "bookmark not found")
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"post_id": postID, "is_bookmarked": false})
}

// ListBookmarks returns the current user's saved posts, most recently saved
// first. Posts deleted by their author since are left out.
// GET /api/v1/bookmarks
func (h *BookmarkHandler) ListBookmarks(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	rows, err := h.DB.Query(r.Context(),
		postSelect+`
		 JOIN bookmark saved ON saved.post_id = p.post_id AND saved.user_id = $1
		 WHERE p.is_deleted = false
		 ORDER BY saved.created_at DESC`,
		userID)
	if err != nil {
		log.Printf("ERROR listing bookmarks: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch bookmarks")
		return
	}
	defer rows.Close()

	posts := []model.Post{}
	for rows.Next() {
		p, err := scanPost(rows, userID)
		if err != nil {
			log.Printf("ERROR scanning bookmarked post: %v", err)
			continue
		}
		posts = append(posts, p)
	}
	if err := attachOriginals(r.Context(), h.DB, posts, userID); err != nil {
		log.Printf("ERROR loading reposted posts: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch bookmarks")
		return
	}
	respondJSON(w, http.StatusOK, posts)
}
