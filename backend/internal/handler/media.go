// Photos and videos: upload, serve, and attach to posts and comments.
//
// Flow: the browser uploads each file to POST /uploads and gets back a
// media_id; publishing a post or comment then lists those IDs, and they are
// attached in the same transaction. Files live in a storage.Store (a
// directory today, S3 later); the media table holds their metadata.
package handler

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxImageBytes     = 10 << 20 // 10 MB
	maxVideoBytes     = 50 << 20 // 50 MB
	maxPendingUploads = 20       // uploaded but not yet attached, per student
	maxPostMedia      = 10
	maxCommentMedia   = 4
)

// allowedMedia maps a sniffed content type to its file extension and size
// limit. The type comes from the file's first bytes (http.DetectContentType),
// never from the client, so a renamed .exe can't pass as a .jpg.
var allowedMedia = map[string]struct {
	ext      string
	maxBytes int64
}{
	"image/jpeg": {"jpg", maxImageBytes},
	"image/png":  {"png", maxImageBytes},
	"image/gif":  {"gif", maxImageBytes},
	"image/webp": {"webp", maxImageBytes},
	"video/mp4":  {"mp4", maxVideoBytes},
	"video/webm": {"webm", maxVideoBytes},
}

// mediaJSON is a correlated subquery returning the media attached to a row
// of `owner` (post or comment) as a JSON array, in order. kind is derived
// from mime_type here rather than stored (see docs/normalization_analysis.md).
func mediaJSON(fk, ownerID string) string {
	return `COALESCE((SELECT json_agg(json_build_object(
	            'media_id', m.media_id,
	            'url', '/api/v1/media/' || m.storage_key,
	            'mime_type', m.mime_type,
	            'kind', CASE WHEN m.mime_type LIKE 'video/%' THEN 'video' ELSE 'image' END)
	          ORDER BY m.position)
	          FROM media m WHERE m.` + fk + ` = ` + ownerID + `), '[]'::json)`
}

// errInvalidMedia means a media ID isn't the caller's pending upload.
var errInvalidMedia = errors.New("invalid media")

// attachMedia attaches the caller's pending uploads to a post or comment
// (fk is "post_id" or "comment_id"), in the given order. Call it inside the
// transaction that creates the owner.
func attachMedia(ctx context.Context, tx pgx.Tx, fk string, ownerID, uploaderID int, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	seen := map[int]bool{}
	for _, id := range ids {
		if seen[id] {
			return errInvalidMedia
		}
		seen[id] = true
	}
	tag, err := tx.Exec(ctx,
		`UPDATE media m SET `+fk+` = $1, position = t.ord - 1
		 FROM unnest($2::int[]) WITH ORDINALITY AS t(id, ord)
		 WHERE m.media_id = t.id AND m.uploader_id = $3
		   AND m.post_id IS NULL AND m.comment_id IS NULL`,
		ownerID, ids, uploaderID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != int64(len(ids)) {
		return errInvalidMedia
	}
	return nil
}

// MediaHandler serves uploads.
type MediaHandler struct {
	DB    *pgxpool.Pool
	Store storage.Store
}

func newStorageKey(ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b) + "." + ext, nil
}

// Upload stores one photo or video and returns its media_id for attaching.
// POST /api/v1/uploads (multipart/form-data, field "file")
func (h *MediaHandler) Upload(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	// Large files on slow connections need longer than the server-wide
	// read timeout; the body is capped just above the largest allowed file.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(5 * time.Minute))
	r.Body = http.MaxBytesReader(w, r.Body, maxVideoBytes+1<<20)

	var pending int
	if err := h.DB.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM media WHERE uploader_id = $1 AND post_id IS NULL AND comment_id IS NULL`,
		userID).Scan(&pending); err != nil {
		log.Printf("ERROR counting uploads: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to upload")
		return
	}
	if pending >= maxPendingUploads {
		respondError(w, http.StatusTooManyRequests, "too many unposted uploads; publish or remove some first")
		return
	}

	mr, err := r.MultipartReader()
	if err != nil {
		respondError(w, http.StatusBadRequest, "expected a multipart upload with a file field")
		return
	}
	var part io.Reader
	for {
		p, err := mr.NextPart()
		if err != nil {
			respondError(w, http.StatusBadRequest, "missing file field")
			return
		}
		if p.FormName() == "file" {
			part = p
			break
		}
	}

	// Sniff the type from the first 512 bytes without consuming them
	br := bufio.NewReaderSize(part, 512)
	head, _ := br.Peek(512)
	mimeType := http.DetectContentType(head)
	kind, ok := allowedMedia[mimeType]
	if !ok {
		respondError(w, http.StatusUnsupportedMediaType,
			"only JPEG, PNG, GIF and WebP images and MP4 and WebM videos are allowed")
		return
	}

	key, err := newStorageKey(kind.ext)
	if err != nil {
		log.Printf("ERROR generating storage key: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to upload")
		return
	}
	size, err := h.Store.Save(key, br, kind.maxBytes)
	var maxBytesErr *http.MaxBytesError
	if errors.Is(err, storage.ErrTooLarge) || errors.As(err, &maxBytesErr) {
		respondError(w, http.StatusRequestEntityTooLarge, "images can be up to 10 MB and videos up to 50 MB")
		return
	}
	if err != nil {
		log.Printf("ERROR saving upload: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to upload")
		return
	}

	var mediaID int
	if err := h.DB.QueryRow(r.Context(),
		`INSERT INTO media (uploader_id, storage_key, mime_type, size_bytes)
		 VALUES ($1, $2, $3, $4) RETURNING media_id`,
		userID, key, mimeType, size).Scan(&mediaID); err != nil {
		log.Printf("ERROR recording upload: %v", err)
		_ = h.Store.Delete(key)
		respondError(w, http.StatusInternalServerError, "failed to upload")
		return
	}

	kindName := "image"
	if mimeType[:5] == "video" {
		kindName = "video"
	}
	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"media_id": mediaID, "url": "/api/v1/media/" + key, "mime_type": mimeType, "kind": kindName,
	})
}

// DeleteUpload removes one of the caller's uploads that isn't attached yet
// (e.g. removed from a post before publishing).
// DELETE /api/v1/uploads/{id}
func (h *MediaHandler) DeleteUpload(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid media ID")
		return
	}

	var key string
	err = h.DB.QueryRow(r.Context(),
		`DELETE FROM media
		 WHERE media_id = $1 AND uploader_id = $2 AND post_id IS NULL AND comment_id IS NULL
		 RETURNING storage_key`, id, userID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "upload not found")
		return
	}
	if err != nil {
		log.Printf("ERROR deleting upload: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete upload")
		return
	}
	if err := h.Store.Delete(key); err != nil {
		log.Printf("ERROR deleting stored file %s: %v", key, err)
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "upload deleted"})
}

// Serve streams a stored file. Media on a live post or comment is public;
// a pending upload only to its uploader; media of deleted content to nobody.
// Range requests work, so videos can be seeked.
// GET /api/v1/media/{key}
func (h *MediaHandler) Serve(w http.ResponseWriter, r *http.Request) {
	viewerID := middleware.GetUserID(r.Context())
	key := chi.URLParam(r, "key")

	var mimeType string
	var uploaderID int
	var live *bool // NULL while unattached
	err := h.DB.QueryRow(r.Context(),
		`SELECT m.mime_type, m.uploader_id,
		        CASE WHEN m.post_id IS NOT NULL THEN NOT p.is_deleted
		             WHEN m.comment_id IS NOT NULL THEN NOT (c.is_deleted OR cp.is_deleted)
		        END
		 FROM media m
		 LEFT JOIN post p     ON p.post_id = m.post_id
		 LEFT JOIN comment c  ON c.comment_id = m.comment_id
		 LEFT JOIN post cp    ON cp.post_id = c.post_id
		 WHERE m.storage_key = $1`, key).Scan(&mimeType, &uploaderID, &live)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		log.Printf("ERROR looking up media: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to load media")
		return
	}
	visible := (live != nil && *live) || (live == nil && viewerID == uploaderID)
	if !visible {
		respondError(w, http.StatusNotFound, "not found")
		return
	}

	f, err := h.Store.Open(key)
	if errors.Is(err, storage.ErrNotFound) {
		respondError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		log.Printf("ERROR opening media %s: %v", key, err)
		respondError(w, http.StatusInternalServerError, "failed to load media")
		return
	}
	defer f.Close()

	// Videos over slow connections outlast the server-wide write timeout
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10 * time.Minute))
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	if live == nil {
		w.Header().Set("Cache-Control", "private, no-store")
	} else {
		// Short, so removed content stops being served from caches soon
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	http.ServeContent(w, r, "", time.Time{}, f)
}
