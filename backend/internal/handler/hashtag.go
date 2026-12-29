// Hashtags: extracted from a post's title and body, stored in
// hashtag/post_hashtag, and used to filter the board and list trending tags.
package handler

import (
	"context"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
)

const (
	maxTagLen      = 50
	maxTagsPerPost = 30 // Instagram's limit
)

var (
	// A tag is # followed by letters, digits or underscores in any script
	// (so #期中考 works). The # must not follow a word character, another
	// #, & (HTML entities like &#39;) or / (URL fragments like /page#top),
	// and "# Heading" doesn't match because of the space.
	hashtagPattern = regexp.MustCompile(`(?:^|[^\p{L}\p{N}_#&/])#([\p{L}\p{N}_]+)`)
	// Code is never tagged: fenced blocks first, then inline spans
	fencedCode = regexp.MustCompile("(?s)```.*?```|~~~.*?~~~")
	inlineCode = regexp.MustCompile("`[^`\n]*`")
)

// extractHashtags returns the distinct lowercase tags in text, in order of
// first appearance, at most maxTagsPerPost. Tags need at least one letter
// (#1 is a list number, not a tag) and at most maxTagLen characters.
func extractHashtags(text string) []string {
	text = inlineCode.ReplaceAllString(fencedCode.ReplaceAllString(text, " "), " ")
	seen := map[string]bool{}
	tags := []string{}
	for _, m := range hashtagPattern.FindAllStringSubmatch(text, -1) {
		tag := strings.ToLower(m[1])
		if seen[tag] || len([]rune(tag)) > maxTagLen || strings.IndexFunc(tag, unicode.IsLetter) < 0 {
			continue
		}
		seen[tag] = true
		tags = append(tags, tag)
		if len(tags) == maxTagsPerPost {
			break
		}
	}
	return tags
}

// normalizeTag turns user input like "#Hualien" into "hualien".
func normalizeTag(s string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(s), "#"))
}

// syncHashtags makes post_hashtag hold exactly the tags in the post's text.
// Call it inside the transaction that writes the post.
func syncHashtags(ctx context.Context, tx pgx.Tx, postID int, text string) error {
	tags := extractHashtags(text)
	if _, err := tx.Exec(ctx, `DELETE FROM post_hashtag WHERE post_id = $1`, postID); err != nil {
		return err
	}
	if len(tags) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO hashtag (name) SELECT unnest($1::text[]) ON CONFLICT (name) DO NOTHING`, tags); err != nil {
		return err
	}
	_, err := tx.Exec(ctx,
		`INSERT INTO post_hashtag (post_id, tag_id)
		 SELECT $1, tag_id FROM hashtag WHERE name = ANY($2::text[])`, postID, tags)
	return err
}

// TrendingHashtags lists the tags used on the most live posts in the last
// week. GET /api/v1/hashtags/trending?limit=10
func (h *PostHandler) TrendingHashtags(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 50 {
		limit = 10
	}

	rows, err := h.DB.Query(r.Context(),
		`SELECT h.name, COUNT(*) AS post_count
		 FROM hashtag h
		 JOIN post_hashtag ph ON ph.tag_id = h.tag_id
		 JOIN post p ON p.post_id = ph.post_id
		 WHERE p.is_deleted = false AND p.created_at > NOW() - INTERVAL '7 days'
		 GROUP BY h.name
		 ORDER BY post_count DESC, h.name
		 LIMIT $1`, limit)
	if err != nil {
		log.Printf("ERROR listing trending hashtags: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch hashtags")
		return
	}
	type trending struct {
		Name      string `json:"name"`
		PostCount int    `json:"post_count"`
	}
	tags, err := pgx.CollectRows(rows, pgx.RowToStructByPos[trending])
	if err != nil {
		log.Printf("ERROR scanning trending hashtags: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch hashtags")
		return
	}
	respondJSON(w, http.StatusOK, tags)
}
