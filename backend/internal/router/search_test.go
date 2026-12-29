package router

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Copies of the indexed expressions in docs/schema.sql (handler's postFTS /
// postHaystack). If these drift from the index definitions, the planner
// stops using the indexes and TestSearchUsesIndexes fails.
const (
	testPostFTS      = `(setweight(to_tsvector('english', p.title), 'A') || setweight(to_tsvector('english', p.body), 'B'))`
	testPostHaystack = `(p.title || ' ' || p.body)`
)

func searchPosts(t *testing.T, c *client, q, sort string) []string {
	t.Helper()
	var r struct {
		Posts []struct {
			Title string `json:"title"`
		} `json:"posts"`
	}
	path := "/posts?q=" + url.QueryEscape(q)
	if sort != "" {
		path += "&sort=" + sort
	}
	c.expect(http.StatusOK, "GET", path, nil, &r)
	titles := []string{}
	for _, p := range r.Posts {
		titles = append(titles, p.Title)
	}
	return titles
}

func TestPostSearch(t *testing.T) {
	author, _ := registered(t)
	for _, p := range []map[string]interface{}{
		{"category_id": 5, "title": "Kumquat midterm study group", "body": "Reviewing linked lists together."},
		{"category_id": 6, "title": "Kumquat room near campus", "body": "Quiet place, good for the midterm season."},
		{"category_id": 5, "title": "資料結構期中考準備", "body": "大家一起準備金桔考試"},
	} {
		author.expect(http.StatusCreated, "POST", "/posts", p, nil)
	}
	viewer := newClient(t)

	t.Run("stemming: studying finds study", func(t *testing.T) {
		got := searchPosts(t, viewer, "kumquat studying", "")
		if len(got) == 0 || got[0] != "Kumquat midterm study group" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("relevance ranks a title hit above a body hit", func(t *testing.T) {
		got := searchPosts(t, viewer, "midterm", "")
		i, j := indexOf(got, "Kumquat midterm study group"), indexOf(got, "Kumquat room near campus")
		if i < 0 || j < 0 || i > j {
			t.Errorf("order = %v; title match should come first", got)
		}
	})

	t.Run("Chinese substring without spaces", func(t *testing.T) {
		if got := searchPosts(t, viewer, "期中考", ""); indexOf(got, "資料結構期中考準備") < 0 {
			t.Errorf("got %v", got)
		}
		if got := searchPosts(t, viewer, "金桔", ""); indexOf(got, "資料結構期中考準備") < 0 {
			t.Errorf("body substring: got %v", got)
		}
	})

	t.Run("typo tolerance", func(t *testing.T) {
		// Trigram word similarity must reach 0.6 (pg_trgm's default):
		// "kumquatt" scores 0.78. Short words with a dropped or swapped letter
		// ("kumqat" 0.57, "kumqaut" 0.57) fall just below and don't match —
		// a known limit of trigram matching on short words.
		if got := searchPosts(t, viewer, "kumquatt", ""); len(got) < 2 {
			t.Errorf("kumquatt should fuzzily match both kumquat posts, got %v", got)
		}
		if got := searchPosts(t, viewer, "kumqat", ""); len(got) != 0 {
			t.Errorf("documented limit changed: kumqat now matches %v", got)
		}
	})

	t.Run("no false positives", func(t *testing.T) {
		if got := searchPosts(t, viewer, "xylophone", ""); len(got) != 0 {
			t.Errorf("got %v", got)
		}
	})

	t.Run("wildcards and punctuation are literal", func(t *testing.T) {
		searchPosts(t, viewer, "100% _ \\ ' \" & | !", "") // must not error
		if got := searchPosts(t, viewer, "%", ""); len(got) != 0 {
			t.Errorf("%% should not match everything, got %d posts", len(got))
		}
	})

	t.Run("explicit sort still applies", func(t *testing.T) {
		got := searchPosts(t, viewer, "kumquat", "new")
		if len(got) < 2 || got[0] != "Kumquat room near campus" {
			t.Errorf("newest first: got %v", got)
		}
	})
}

func indexOf(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}
	return -1
}

func TestCourseSearch(t *testing.T) {
	c := newClient(t)
	search := func(q string) []string {
		var courses []struct {
			CourseCode string `json:"course_code"`
		}
		c.expect(http.StatusOK, "GET", "/courses?q="+url.QueryEscape(q), nil, &courses)
		out := []string{}
		for _, x := range courses {
			out = append(out, x.CourseCode)
		}
		return out
	}

	for _, tt := range []struct{ q, want string }{
		{"algoritm", "CSIE_203"},  // typo
		{"databse", "CSIE_E204"},  // typo
		{"資料結", "CSIE_202"},       // Chinese prefix
		{"csie_305", "CSIE_305"},  // code, case-insensitive
		{"Operating", "CSIE_305"}, // plain substring
	} {
		if got := search(tt.q); indexOf(got, tt.want) < 0 {
			t.Errorf("q=%q: got %v, want it to include %s", tt.q, got, tt.want)
		}
	}
	if got := search("xylophone"); len(got) != 0 {
		t.Errorf("unrelated query matched %v", got)
	}
}

// At realistic volume the planner must choose the search indexes on its own.
// The test inserts 20,000 filler posts inside a transaction (rolled back
// afterwards), refreshes statistics, and checks the EXPLAIN plans. On the tiny
// seed data a sequential scan would win, which says nothing about the indexes.
func TestSearchUsesIndexes(t *testing.T) {
	if testPool == nil {
		t.Skip("integration tests skipped (-short)")
	}
	ctx := context.Background()
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	setup := []string{
		`INSERT INTO "user" (email, username, password_hash, display_name)
		 VALUES ('499999999@gms.ndhu.edu.tw', 'bulk_loader', 'x', 'Bulk')`,
		`INSERT INTO post (user_id, category_id, title, body)
		 SELECT (SELECT user_id FROM "user" WHERE username = 'bulk_loader'), 1 + i % 6,
		        'Filler post ' || i || ' about topic ' || (i % 97),
		        'Body text number ' || i || ' discussing campus item ' || (i % 89)
		 FROM generate_series(1, 20000) AS i`,
		// GIN indexes buffer new entries in a "pending list" that autovacuum
		// merges later; the planner charges for scanning it, so merge it now
		// as a real database would have by the time anyone searches.
		`SELECT gin_clean_pending_list('idx_post_fts'::regclass)`,
		`SELECT gin_clean_pending_list('idx_post_trgm'::regclass)`,
		`ANALYZE post`,
		`ANALYZE course`,
	}
	for _, sql := range setup {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}

	explain := func(sql string) string {
		rows, err := tx.Query(ctx, `EXPLAIN `+sql)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var plan strings.Builder
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				t.Fatal(err)
			}
			plan.WriteString(line + "\n")
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("EXPLAIN failed: %v", err)
		}
		return plan.String()
	}

	for _, tt := range []struct{ name, where, index string }{
		{"full-text", testPostFTS + ` @@ websearch_to_tsquery('english', 'midterm')`, "idx_post_fts"},
		{"substring", testPostHaystack + ` ILIKE '%期中考%'`, "idx_post_trgm"},
		{"fuzzy", `'kumqat' <% ` + testPostHaystack, "idx_post_trgm"},
	} {
		plan := explain(`SELECT p.post_id FROM post p WHERE p.is_deleted = false AND ` + tt.where)
		if !strings.Contains(plan, tt.index) {
			t.Errorf("%s search doesn't use %s:\n%s", tt.name, tt.index, plan)
		}
	}

	// The real handler ORs all three; the planner should combine the indexes
	combined := explain(`SELECT p.post_id FROM post p WHERE p.is_deleted = false AND (` +
		testPostFTS + ` @@ websearch_to_tsquery('english', 'midterm') OR ` +
		testPostHaystack + ` ILIKE '%midterm%' OR 'midterm' <% ` + testPostHaystack + `)`)
	if !strings.Contains(combined, "BitmapOr") || !strings.Contains(combined, "idx_post_fts") {
		t.Errorf("combined search should BitmapOr the indexes:\n%s", combined)
	}
}
