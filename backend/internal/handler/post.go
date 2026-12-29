// Community board handlers — posts and comments with anonymity.
//
// Key design decisions:
//   - Anonymity is per-post/comment, not per-user. A user can post
//     anonymously in one thread and publicly in another. Anonymous items
//     are returned with "author": null — user_id is never serialized.
//   - Soft deletes: setting is_deleted=true instead of DELETE FROM.
//     This preserves thread structure — a deleted comment that has replies
//     is still returned (body blanked) so its replies stay attached.
//   - Score and comment counts are computed in SQL at query time, the same
//     way academic progress is, so they can never go stale.
package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostHandler holds the DB pool for community board endpoints.
type PostHandler struct {
	DB *pgxpool.Pool
}

const (
	maxTitleLen = 300   // post.title is VARCHAR(300)
	maxBodyLen  = 20000 // keeps posts/comments to a sane size
)

// ListCategories returns all board categories: the built-in ones first,
// then student-created ones in the order they were made.
// GET /api/v1/categories
func (h *PostHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(
		r.Context(),
		`SELECT category_id, name_en, name_zh, description_en, description_zh, icon
		 FROM category
		 ORDER BY category_id`,
	)
	if err != nil {
		log.Printf("ERROR listing categories: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch categories")
		return
	}
	defer rows.Close()

	categories := []model.Category{}
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.CategoryID, &c.NameEN, &c.NameZH, &c.DescriptionEN, &c.DescriptionZH, &c.Icon); err != nil {
			log.Printf("ERROR scanning category: %v", err)
			continue
		}
		categories = append(categories, c)
	}

	respondJSON(w, http.StatusOK, categories)
}

// Search expressions, identical to the ones indexed in docs/schema.sql
// (idx_post_fts, idx_post_trgm) so the planner can use those indexes.
const (
	postFTS      = `(setweight(to_tsvector('english', p.title), 'A') || setweight(to_tsvector('english', p.body), 'B'))`
	postHaystack = `(p.title || ' ' || p.body)`
)

// postSelect is the shared SELECT for posts. $1 is always the viewer's
// user_id (0 when logged out) and is used for liked and is_bookmarked.
var postSelect = `SELECT p.post_id, p.user_id, u.username, u.display_name,
	p.category_id, p.course_id, c.course_code, p.title, p.body,
	p.is_anonymous, p.language, p.created_at, p.updated_at,
	(SELECT COUNT(*) FROM content_like l
	  WHERE l.target_type = 'post' AND l.target_id = p.post_id) AS like_count,
	(SELECT COUNT(*) FROM comment cm
	  WHERE cm.post_id = p.post_id AND cm.is_deleted = false) AS comment_count,
	EXISTS (SELECT 1 FROM content_like l
	        WHERE l.target_type = 'post' AND l.target_id = p.post_id AND l.user_id = $1) AS liked,
	EXISTS (SELECT 1 FROM bookmark bm WHERE bm.post_id = p.post_id AND bm.user_id = $1) AS is_bookmarked,
	ARRAY(SELECT h.name FROM post_hashtag ph JOIN hashtag h ON h.tag_id = ph.tag_id
	      WHERE ph.post_id = p.post_id ORDER BY h.name COLLATE "C") AS hashtags,
	p.repost_of_id,
	(SELECT COUNT(*) FROM post rp
	  WHERE rp.repost_of_id = p.post_id AND rp.is_deleted = false) AS repost_count,
	EXISTS (SELECT 1 FROM post rp
	        WHERE rp.repost_of_id = p.post_id AND rp.user_id = $1 AND rp.is_deleted = false) AS reposted,
	` + mediaJSON("post_id", "p.post_id") + ` AS media
	FROM post p
	JOIN "user" u ON u.user_id = p.user_id
	LEFT JOIN course c ON c.course_id = p.course_id`

// scanPost scans a postSelect row and applies the anonymity rules for viewerID.
func scanPost(row pgx.Row, viewerID int) (model.Post, error) {
	var p model.Post
	var author model.Author
	err := row.Scan(
		&p.PostID, &p.UserID, &author.Username, &author.DisplayName,
		&p.CategoryID, &p.CourseID, &p.CourseCode, &p.Title, &p.Body,
		&p.IsAnonymous, &p.Language, &p.CreatedAt, &p.UpdatedAt,
		&p.LikeCount, &p.CommentCount, &p.Liked, &p.IsBookmarked, &p.Hashtags,
		&p.RepostOfID, &p.RepostCount, &p.Reposted, &p.Media,
	)
	if err != nil {
		return p, err
	}
	author.UserID = p.UserID
	if !p.IsAnonymous {
		p.Author = &author
	}
	p.IsMine = viewerID != 0 && p.UserID == viewerID
	return p, nil
}

// getPost loads one non-deleted post as seen by viewerID.
func (h *PostHandler) getPost(ctx context.Context, postID, viewerID int) (model.Post, error) {
	p, err := scanPost(h.DB.QueryRow(ctx,
		postSelect+` WHERE p.post_id = $2 AND p.is_deleted = false`,
		viewerID, postID,
	), viewerID)
	if err != nil {
		return p, err
	}
	posts := []model.Post{p}
	err = attachOriginals(ctx, h.DB, posts, viewerID)
	return posts[0], err
}

// attachOriginals fills RepostOf for the reposts in posts, loading all the
// originals in one query. Deleted originals are left nil.
func attachOriginals(ctx context.Context, db *pgxpool.Pool, posts []model.Post, viewerID int) error {
	ids := []int{}
	for _, p := range posts {
		if p.RepostOfID != nil {
			ids = append(ids, *p.RepostOfID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := db.Query(ctx,
		postSelect+` WHERE p.post_id = ANY($2) AND p.is_deleted = false`, viewerID, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	originals := map[int]*model.Post{}
	for rows.Next() {
		o, err := scanPost(rows, viewerID)
		if err != nil {
			return err
		}
		originals[o.PostID] = &o
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range posts {
		if posts[i].RepostOfID != nil {
			posts[i].RepostOf = originals[*posts[i].RepostOfID]
		}
	}
	return nil
}

// ListPosts returns a page of posts, newest first by default.
// GET /api/v1/posts?category_id=3&course_code=CSIE_202&tag=期中考&q=exam&sort=new|top|relevance&page=1&limit=20
//
// With q, sort defaults to relevance.
//
// Response: {"posts": [...], "page": 1, "limit": 20, "has_more": true}
func (h *PostHandler) ListPosts(w http.ResponseWriter, r *http.Request) {
	viewerID := middleware.GetUserID(r.Context())
	params := r.URL.Query()

	// Pagination defaults
	page, _ := strconv.Atoi(params.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(params.Get("limit"))
	if limit < 1 || limit > 50 {
		limit = 20
	}
	offset := (page - 1) * limit

	query := postSelect + ` WHERE p.is_deleted = false`
	args := []interface{}{viewerID}
	argIdx := 2

	if catID := params.Get("category_id"); catID != "" {
		id, err := strconv.Atoi(catID)
		if err != nil {
			respondError(w, http.StatusBadRequest, "category_id must be an integer")
			return
		}
		query += ` AND p.category_id = $` + itoa(argIdx)
		args = append(args, id)
		argIdx++
	}
	if code := params.Get("course_code"); code != "" {
		query += ` AND c.course_code = $` + itoa(argIdx)
		args = append(args, strings.ToUpper(code))
		argIdx++
	}
	if tag := normalizeTag(params.Get("tag")); tag != "" {
		query += ` AND EXISTS (SELECT 1 FROM post_hashtag ph JOIN hashtag h ON h.tag_id = ph.tag_id
		                       WHERE ph.post_id = p.post_id AND h.name = $` + itoa(argIdx) + `)`
		args = append(args, tag)
		argIdx++
	}
	q := strings.TrimSpace(params.Get("q"))
	relevance := ""
	if q != "" {
		// A post matches when any of these hits (OR):
		//   1. full-text search — English stemming ("studying" finds "study")
		//   2. substring (ILIKE) — the only option for unspaced Chinese
		//   3. trigram word similarity (<%) — tolerates typos
		// The expressions match idx_post_fts / idx_post_trgm exactly.
		qIdx, patIdx := itoa(argIdx), itoa(argIdx+1)
		query += ` AND (` + postFTS + ` @@ websearch_to_tsquery('english', $` + qIdx + `)
		            OR ` + postHaystack + ` ILIKE $` + patIdx + `
		            OR $` + qIdx + ` <% ` + postHaystack + `)`
		args = append(args, q, "%"+escapeLike(q)+"%")
		argIdx += 2

		// Relevance: weighted full-text rank, plus boosts for a title hit
		// and for close fuzzy matches, so Chinese and typo matches rank too.
		relevance = `ts_rank(` + postFTS + `, websearch_to_tsquery('english', $` + qIdx + `)) * 2
		    + CASE WHEN p.title ILIKE $` + patIdx + ` THEN 1 ELSE 0 END
		    + CASE WHEN p.body ILIKE $` + patIdx + ` THEN 0.3 ELSE 0 END
		    + word_similarity($` + qIdx + `, p.title)`
	}

	sort := params.Get("sort")
	if sort == "" && relevance != "" {
		sort = "relevance"
	}
	switch {
	case sort == "top":
		query += ` ORDER BY like_count DESC, p.created_at DESC`
	case sort == "relevance" && relevance != "":
		query += ` ORDER BY ` + relevance + ` DESC, p.created_at DESC`
	default:
		query += ` ORDER BY p.created_at DESC`
	}

	// Fetch one extra row to know whether another page exists
	query += ` LIMIT $` + itoa(argIdx) + ` OFFSET $` + itoa(argIdx+1)
	args = append(args, limit+1, offset)

	rows, err := h.DB.Query(r.Context(), query, args...)
	if err != nil {
		log.Printf("ERROR listing posts: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch posts")
		return
	}
	defer rows.Close()

	posts := []model.Post{}
	for rows.Next() {
		p, err := scanPost(rows, viewerID)
		if err != nil {
			log.Printf("ERROR scanning post: %v", err)
			continue
		}
		posts = append(posts, p)
	}

	hasMore := len(posts) > limit
	if hasMore {
		posts = posts[:limit]
	}
	if err := attachOriginals(r.Context(), h.DB, posts, viewerID); err != nil {
		log.Printf("ERROR loading reposted posts: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch posts")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"posts":    posts,
		"page":     page,
		"limit":    limit,
		"has_more": hasMore,
	})
}

// GetPost returns a single post with its comments.
// GET /api/v1/posts/{id}
//
// Comments come back as a flat list ordered by creation time; the client
// builds the tree from parent_comment_id.
func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	viewerID := middleware.GetUserID(r.Context())
	postID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post ID")
		return
	}

	p, err := h.getPost(r.Context(), postID, viewerID)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "post not found")
		return
	}
	if err != nil {
		log.Printf("ERROR fetching post: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch post")
		return
	}

	// Get comments for this post. Deleted comments are kept only when
	// they still have a live reply, so threads don't lose their middle.
	rows, err := h.DB.Query(
		r.Context(),
		`SELECT cm.comment_id, cm.post_id, cm.user_id, u.username, u.display_name,
		        cm.parent_comment_id, cm.body, cm.is_anonymous, cm.is_deleted,
		        cm.created_at, cm.updated_at,
		        (SELECT COUNT(*) FROM content_like l
		          WHERE l.target_type = 'comment' AND l.target_id = cm.comment_id),
		        EXISTS (SELECT 1 FROM content_like l
		                WHERE l.target_type = 'comment' AND l.target_id = cm.comment_id
		                  AND l.user_id = $2),
		        `+mediaJSON("comment_id", "cm.comment_id")+`
		 FROM comment cm
		 JOIN "user" u ON u.user_id = cm.user_id
		 WHERE cm.post_id = $1
		   AND (cm.is_deleted = false OR EXISTS (
		         SELECT 1 FROM comment child
		         WHERE child.parent_comment_id = cm.comment_id AND child.is_deleted = false))
		 ORDER BY cm.created_at ASC`,
		postID, viewerID,
	)
	if err != nil {
		log.Printf("ERROR listing comments: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch comments")
		return
	}
	defer rows.Close()

	comments := []model.Comment{}
	for rows.Next() {
		var c model.Comment
		var author model.Author
		if err := rows.Scan(
			&c.CommentID, &c.PostID, &c.UserID, &author.Username, &author.DisplayName,
			&c.ParentCommentID, &c.Body, &c.IsAnonymous, &c.IsDeleted,
			&c.CreatedAt, &c.UpdatedAt, &c.LikeCount, &c.Liked, &c.Media,
		); err != nil {
			log.Printf("ERROR scanning comment: %v", err)
			continue
		}
		author.UserID = c.UserID
		if c.IsDeleted {
			c.Body = "" // placeholder for a deleted comment that still has replies
			c.Media = []model.Media{}
		} else if !c.IsAnonymous {
			c.Author = &author
		}
		c.IsMine = viewerID != 0 && c.UserID == viewerID && !c.IsDeleted
		comments = append(comments, c)
	}

	type PostWithComments struct {
		model.Post
		Comments []model.Comment `json:"comments"`
	}

	respondJSON(w, http.StatusOK, PostWithComments{Post: p, Comments: comments})
}

// validateText trims s and checks it is non-empty and at most max bytes.
func validateText(s string, max int) (string, bool) {
	s = strings.TrimSpace(s)
	return s, s != "" && len(s) <= max
}

// CreatePost creates a new community post.
// POST /api/v1/posts
// Body: {"category_id": 1, "title": "...", "body": "...", "is_anonymous": false,
//
//	"course_code": "CSIE_202", "language": "en", "media_ids": [12, 13]}
//
// course_code, language and media_ids are optional; with media the body
// may be empty (a photo post).
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req struct {
		CategoryID  int     `json:"category_id"`
		Title       string  `json:"title"`
		Body        string  `json:"body"`
		IsAnonymous bool    `json:"is_anonymous"`
		CourseCode  *string `json:"course_code"`
		Language    string  `json:"language"`
		MediaIDs    []int   `json:"media_ids"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	title, okTitle := validateText(req.Title, maxTitleLen)
	body, okBody := validateText(req.Body, maxBodyLen)
	if !okBody && body == "" && len(req.MediaIDs) > 0 {
		okBody = true // a photo or video post needs no text
	}
	if !okTitle || !okBody {
		respondError(w, http.StatusBadRequest, "title (max 300 chars) and body (or a photo/video) are required")
		return
	}
	if len(req.MediaIDs) > maxPostMedia {
		respondError(w, http.StatusBadRequest, "a post can have at most 10 photos or videos")
		return
	}
	if req.Language == "" {
		req.Language = "en"
	}
	if req.Language != "en" && req.Language != "zh" {
		respondError(w, http.StatusBadRequest, "language must be en or zh")
		return
	}

	// Resolve the optional course link from its public code to course_id
	var courseID *int
	if req.CourseCode != nil && *req.CourseCode != "" {
		var id int
		err := h.DB.QueryRow(r.Context(),
			`SELECT course_id FROM course WHERE course_code = $1`,
			strings.ToUpper(*req.CourseCode),
		).Scan(&id)
		if err != nil {
			respondError(w, http.StatusBadRequest, "unknown course_code")
			return
		}
		courseID = &id
	}

	// The post and its hashtags are written in one transaction
	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		log.Printf("ERROR starting post transaction: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create post")
		return
	}
	defer tx.Rollback(ctx) // no-op after Commit

	var postID int
	err = tx.QueryRow(
		ctx,
		`INSERT INTO post (user_id, category_id, course_id, title, body, is_anonymous, language)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING post_id`,
		userID, req.CategoryID, courseID, title, body, req.IsAnonymous, req.Language,
	).Scan(&postID)
	if err != nil {
		if isForeignKeyViolation(err) {
			respondError(w, http.StatusBadRequest, "unknown category_id")
			return
		}
		log.Printf("ERROR creating post: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create post")
		return
	}
	if err := syncHashtags(ctx, tx, postID, title+"\n"+body); err != nil {
		log.Printf("ERROR tagging post: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create post")
		return
	}
	if err := attachMedia(ctx, tx, "post_id", postID, userID, req.MediaIDs); err != nil {
		if errors.Is(err, errInvalidMedia) {
			respondError(w, http.StatusBadRequest, "media_ids must be your own uploads, not yet posted")
			return
		}
		log.Printf("ERROR attaching media: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create post")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		log.Printf("ERROR committing post: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create post")
		return
	}

	h.respondPost(w, r, http.StatusCreated, postID, userID)
}

// respondPost re-reads a post through postSelect so create/update responses
// have the same shape (author, like_count, ...) as GET.
func (h *PostHandler) respondPost(w http.ResponseWriter, r *http.Request, status, postID, viewerID int) {
	p, err := h.getPost(r.Context(), postID, viewerID)
	if err != nil {
		log.Printf("ERROR re-reading post %d: %v", postID, err)
		respondError(w, http.StatusInternalServerError, "failed to load post")
		return
	}
	respondJSON(w, status, p)
}

// UpdatePost edits an existing post (only by its author).
// PUT /api/v1/posts/{id}
// Body: any of {"title", "body", "is_anonymous"}
func (h *PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	postID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post ID")
		return
	}

	var req struct {
		Title       *string `json:"title"`
		Body        *string `json:"body"`
		IsAnonymous *bool   `json:"is_anonymous"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Title != nil {
		t, ok := validateText(*req.Title, maxTitleLen)
		if !ok {
			respondError(w, http.StatusBadRequest, "title must be 1 to 300 characters")
			return
		}
		req.Title = &t
	}
	if req.Body != nil {
		b, ok := validateText(*req.Body, maxBodyLen)
		if !ok {
			respondError(w, http.StatusBadRequest, "body must not be empty")
			return
		}
		req.Body = &b
	}

	// Re-tag from the updated text in the same transaction
	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		log.Printf("ERROR starting post transaction: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to update post")
		return
	}
	defer tx.Rollback(ctx) // no-op after Commit

	var title, body string
	err = tx.QueryRow(
		ctx,
		`UPDATE post
		 SET title = COALESCE($1, title),
		     body = COALESCE($2, body),
		     is_anonymous = COALESCE($3, is_anonymous),
		     updated_at = NOW()
		 WHERE post_id = $4 AND user_id = $5 AND is_deleted = false
		 RETURNING title, body`,
		req.Title, req.Body, req.IsAnonymous, postID, userID,
	).Scan(&title, &body)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "post not found or not yours")
		return
	}
	if err != nil {
		log.Printf("ERROR updating post: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to update post")
		return
	}
	if err := syncHashtags(ctx, tx, postID, title+"\n"+body); err != nil {
		log.Printf("ERROR tagging post: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to update post")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		log.Printf("ERROR committing post: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to update post")
		return
	}

	h.respondPost(w, r, http.StatusOK, postID, userID)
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
		r.Context(),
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

// commentMedia loads a comment's photos and videos.
func (h *PostHandler) commentMedia(ctx context.Context, commentID int) ([]model.Media, error) {
	media := []model.Media{}
	err := h.DB.QueryRow(ctx, `SELECT `+mediaJSON("comment_id", "$1::int"), commentID).Scan(&media)
	return media, err
}

// commentReturning is the RETURNING list shared by comment writes.
const commentReturning = `RETURNING comment_id, post_id, user_id, parent_comment_id,
	body, is_anonymous, is_deleted, created_at, updated_at`

func scanCommentRow(row pgx.Row) (model.Comment, error) {
	var c model.Comment
	err := row.Scan(&c.CommentID, &c.PostID, &c.UserID, &c.ParentCommentID,
		&c.Body, &c.IsAnonymous, &c.IsDeleted, &c.CreatedAt, &c.UpdatedAt)
	c.IsMine = true // only the author can create or edit a comment
	return c, err
}

// CreateComment adds a comment to a post.
// POST /api/v1/posts/{id}/comments
// Body: {"body": "...", "is_anonymous": false, "parent_comment_id": null, "media_ids": [14]}
//
// A reply's parent must be a live comment on the same post. With media the
// body may be empty.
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
		MediaIDs        []int  `json:"media_ids"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	body, ok := validateText(req.Body, maxBodyLen)
	if !ok && !(body == "" && len(req.MediaIDs) > 0) {
		respondError(w, http.StatusBadRequest, "body (or a photo/video) is required")
		return
	}
	if len(req.MediaIDs) > maxCommentMedia {
		respondError(w, http.StatusBadRequest, "a comment can have at most 4 photos or videos")
		return
	}

	// The post must exist and not be deleted
	var postExists bool
	if err := h.DB.QueryRow(r.Context(),
		`SELECT EXISTS (SELECT 1 FROM post WHERE post_id = $1 AND is_deleted = false)`,
		postID,
	).Scan(&postExists); err != nil || !postExists {
		respondError(w, http.StatusNotFound, "post not found")
		return
	}

	// The FK alone would accept a parent from a different post, which
	// would corrupt the thread tree — check it explicitly.
	if req.ParentCommentID != nil {
		var parentOK bool
		if err := h.DB.QueryRow(r.Context(),
			`SELECT EXISTS (SELECT 1 FROM comment
			                WHERE comment_id = $1 AND post_id = $2 AND is_deleted = false)`,
			*req.ParentCommentID, postID,
		).Scan(&parentOK); err != nil || !parentOK {
			respondError(w, http.StatusBadRequest, "parent comment not found on this post")
			return
		}
	}

	// The comment and its media are written in one transaction
	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		log.Printf("ERROR starting comment transaction: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}
	defer tx.Rollback(ctx) // no-op after Commit

	comment, err := scanCommentRow(tx.QueryRow(
		ctx,
		`INSERT INTO comment (post_id, user_id, parent_comment_id, body, is_anonymous)
		 VALUES ($1, $2, $3, $4, $5) `+commentReturning,
		postID, userID, req.ParentCommentID, body, req.IsAnonymous,
	))
	if err != nil {
		log.Printf("ERROR creating comment: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}
	if err := attachMedia(ctx, tx, "comment_id", comment.CommentID, userID, req.MediaIDs); err != nil {
		if errors.Is(err, errInvalidMedia) {
			respondError(w, http.StatusBadRequest, "media_ids must be your own uploads, not yet posted")
			return
		}
		log.Printf("ERROR attaching media: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		log.Printf("ERROR committing comment: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}
	if comment.Media, err = h.commentMedia(ctx, comment.CommentID); err != nil {
		log.Printf("ERROR loading comment media: %v", err)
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
	body, ok := validateText(req.Body, maxBodyLen)
	if !ok {
		respondError(w, http.StatusBadRequest, "body is required")
		return
	}

	comment, err := scanCommentRow(h.DB.QueryRow(
		r.Context(),
		`UPDATE comment
		 SET body = $1, updated_at = NOW()
		 WHERE comment_id = $2 AND user_id = $3 AND is_deleted = false `+commentReturning,
		body, commentID, userID,
	))
	if err != nil {
		respondError(w, http.StatusNotFound, "comment not found or not yours")
		return
	}
	if comment.Media, err = h.commentMedia(r.Context(), commentID); err != nil {
		log.Printf("ERROR loading comment media: %v", err)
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
		r.Context(),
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
