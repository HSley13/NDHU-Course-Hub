// Community board handlers — posts and comments with anonymity.
//
// Key design decisions:
//   - Anonymity is per-post/comment, not per-user. A user can post
//     anonymously in one thread and publicly in another.
//   - Soft deletes: setting is_deleted=true instead of DELETE FROM.
//     This preserves thread structure — a reply to a deleted post
//     still makes sense because the parent row still exists.
//   - Vote counts are computed by the frontend via the votes endpoint.
package handler

import (
	"context"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostHandler holds the DB pool for community board endpoints.
type PostHandler struct {
	DB *pgxpool.Pool
}

// ListCategories returns all 8 community board categories.
// GET /api/v1/categories
func (h *PostHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(
		context.Background(),
		`SELECT category_id, name_en, name_zh, description, sort_order
		 FROM category
		 ORDER BY sort_order`,
	)
	if err != nil {
		log.Printf("ERROR listing categories: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch categories")
		return
	}
	defer rows.Close()

	var categories []model.Category
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.CategoryID, &c.NameEN, &c.NameZH, &c.Description, &c.SortOrder); err != nil {
			log.Printf("ERROR scanning category: %v", err)
			continue
		}
		categories = append(categories, c)
	}

	respondJSON(w, http.StatusOK, categories)
}

// ListPosts returns posts, optionally filtered by category.
// GET /api/v1/posts?category_id=3&page=1&limit=20
//
// Anonymous posts have their user_id masked to 0 in the response
// so the frontend can't reveal the author.
func (h *PostHandler) ListPosts(w http.ResponseWriter, r *http.Request) {
	// Pagination defaults
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 50 {
		limit = 20
	}
	offset := (page - 1) * limit

	query := `SELECT post_id, user_id, category_id, title, body,
	                 is_anonymous, created_at, updated_at
	          FROM post
	          WHERE is_deleted = false`
	var args []interface{}
	argIdx := 1

	if catID := r.URL.Query().Get("category_id"); catID != "" {
		query += ` AND category_id = $` + itoa(argIdx)
		args = append(args, catID)
		argIdx++
	}

	query += ` ORDER BY created_at DESC LIMIT $` + itoa(argIdx) + ` OFFSET $` + itoa(argIdx+1)
	args = append(args, limit, offset)

	rows, err := h.DB.Query(context.Background(), query, args...)
	if err != nil {
		log.Printf("ERROR listing posts: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch posts")
		return
	}
	defer rows.Close()

	var posts []model.Post
	for rows.Next() {
		var p model.Post
		if err := rows.Scan(&p.PostID, &p.UserID, &p.CategoryID, &p.Title, &p.Body, &p.IsAnonymous, &p.CreatedAt, &p.UpdatedAt); err != nil {
			log.Printf("ERROR scanning post: %v", err)
			continue
		}
		// Mask anonymous authors — the frontend should never know who posted
		if p.IsAnonymous {
			p.UserID = 0
		}
		posts = append(posts, p)
	}

	respondJSON(w, http.StatusOK, posts)
}

// GetPost returns a single post with its comments.
// GET /api/v1/posts/{id}
func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post ID")
		return
	}

	// Get the post
	var p model.Post
	err = h.DB.QueryRow(
		context.Background(),
		`SELECT post_id, user_id, category_id, title, body,
		        is_anonymous, created_at, updated_at
		 FROM post
		 WHERE post_id = $1 AND is_deleted = false`,
		postID,
	).Scan(&p.PostID, &p.UserID, &p.CategoryID, &p.Title, &p.Body, &p.IsAnonymous, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		respondError(w, http.StatusNotFound, "post not found")
		return
	}

	if p.IsAnonymous {
		p.UserID = 0
	}

	// Get comments for this post
	rows, err := h.DB.Query(
		context.Background(),
		`SELECT comment_id, post_id, user_id, parent_comment_id, body,
		        is_anonymous, created_at, updated_at
		 FROM comment
		 WHERE post_id = $1 AND is_deleted = false
		 ORDER BY created_at ASC`,
		postID,
	)
	if err != nil {
		log.Printf("ERROR listing comments: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch comments")
		return
	}
	defer rows.Close()

	var comments []model.Comment
	for rows.Next() {
		var c model.Comment
		if err := rows.Scan(&c.CommentID, &c.PostID, &c.UserID, &c.ParentCommentID, &c.Body, &c.IsAnonymous, &c.CreatedAt, &c.UpdatedAt); err != nil {
			log.Printf("ERROR scanning comment: %v", err)
			continue
		}
		if c.IsAnonymous {
			c.UserID = 0
		}
		comments = append(comments, c)
	}

	type PostWithComments struct {
		model.Post
		Comments []model.Comment `json:"comments"`
	}

	respondJSON(w, http.StatusOK, PostWithComments{Post: p, Comments: comments})
}

// CreatePost creates a new community post.
// POST /api/v1/posts
// Body: {"category_id": 1, "title": "...", "body": "...", "is_anonymous": false}
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req struct {
		CategoryID  int    `json:"category_id"`
		Title       string `json:"title"`
		Body        string `json:"body"`
		IsAnonymous bool   `json:"is_anonymous"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.Title == "" || req.Body == "" {
		respondError(w, http.StatusBadRequest, "title and body are required")
		return
	}

	var post model.Post
	err := h.DB.QueryRow(
		context.Background(),
		`INSERT INTO post (user_id, category_id, title, body, is_anonymous)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING post_id, user_id, category_id, title, body, is_anonymous, created_at, updated_at`,
		userID, req.CategoryID, req.Title, req.Body, req.IsAnonymous,
	).Scan(&post.PostID, &post.UserID, &post.CategoryID, &post.Title, &post.Body, &post.IsAnonymous, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		log.Printf("ERROR creating post: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create post")
		return
	}

	if post.IsAnonymous {
		post.UserID = 0
	}

	respondJSON(w, http.StatusCreated, post)
}

// UpdatePost edits an existing post (only by its author).
// PUT /api/v1/posts/{id}
func (h *PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	postID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post ID")
		return
	}

	var req struct {
		Title *string `json:"title"`
		Body  *string `json:"body"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	var post model.Post
	err = h.DB.QueryRow(
		context.Background(),
		`UPDATE post
		 SET title = COALESCE($1, title),
		     body = COALESCE($2, body),
		     updated_at = NOW()
		 WHERE post_id = $3 AND user_id = $4 AND is_deleted = false
		 RETURNING post_id, user_id, category_id, title, body, is_anonymous, created_at, updated_at`,
		req.Title, req.Body, postID, userID,
	).Scan(&post.PostID, &post.UserID, &post.CategoryID, &post.Title, &post.Body, &post.IsAnonymous, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		respondError(w, http.StatusNotFound, "post not found or not yours")
		return
	}

	respondJSON(w, http.StatusOK, post)
}

// DeletePost soft-deletes a post (only by its author).
// DELETE /api/v1/posts/{id}
func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	postID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post ID")
		return
	}

	tag, err := h.DB.Exec(
		context.Background(),
		`UPDATE post SET is_deleted = true, updated_at = NOW()
		 WHERE post_id = $1 AND user_id = $2 AND is_deleted = false`,
		postID, userID,
	)
	if err != nil {
		log.Printf("ERROR soft-deleting post: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete post")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "post not found or not yours")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "post deleted"})
}

// CreateComment adds a comment to a post.
// POST /api/v1/posts/{id}/comments
// Body: {"body": "...", "is_anonymous": false, "parent_comment_id": null}
func (h *PostHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	postID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post ID")
		return
	}

	var req struct {
		Body            string `json:"body"`
		IsAnonymous     bool   `json:"is_anonymous"`
		ParentCommentID *int   `json:"parent_comment_id"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.Body == "" {
		respondError(w, http.StatusBadRequest, "body is required")
		return
	}

	var comment model.Comment
	err = h.DB.QueryRow(
		context.Background(),
		`INSERT INTO comment (post_id, user_id, parent_comment_id, body, is_anonymous)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING comment_id, post_id, user_id, parent_comment_id, body, is_anonymous, created_at, updated_at`,
		postID, userID, req.ParentCommentID, req.Body, req.IsAnonymous,
	).Scan(&comment.CommentID, &comment.PostID, &comment.UserID, &comment.ParentCommentID, &comment.Body, &comment.IsAnonymous, &comment.CreatedAt, &comment.UpdatedAt)
	if err != nil {
		log.Printf("ERROR creating comment: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}

	if comment.IsAnonymous {
		comment.UserID = 0
	}

	respondJSON(w, http.StatusCreated, comment)
}

// UpdateComment edits an existing comment (only by its author).
// PUT /api/v1/comments/{id}
func (h *PostHandler) UpdateComment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	commentID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid comment ID")
		return
	}

	var req struct {
		Body string `json:"body"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	var comment model.Comment
	err = h.DB.QueryRow(
		context.Background(),
		`UPDATE comment
		 SET body = $1, updated_at = NOW()
		 WHERE comment_id = $2 AND user_id = $3 AND is_deleted = false
		 RETURNING comment_id, post_id, user_id, parent_comment_id, body, is_anonymous, created_at, updated_at`,
		req.Body, commentID, userID,
	).Scan(&comment.CommentID, &comment.PostID, &comment.UserID, &comment.ParentCommentID, &comment.Body, &comment.IsAnonymous, &comment.CreatedAt, &comment.UpdatedAt)
	if err != nil {
		respondError(w, http.StatusNotFound, "comment not found or not yours")
		return
	}

	respondJSON(w, http.StatusOK, comment)
}

// DeleteComment soft-deletes a comment (only by its author).
// DELETE /api/v1/comments/{id}
func (h *PostHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	commentID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid comment ID")
		return
	}

	tag, err := h.DB.Exec(
		context.Background(),
		`UPDATE comment SET is_deleted = true, updated_at = NOW()
		 WHERE comment_id = $1 AND user_id = $2 AND is_deleted = false`,
		commentID, userID,
	)
	if err != nil {
		log.Printf("ERROR soft-deleting comment: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete comment")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "comment not found or not yours")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "comment deleted"})
}
