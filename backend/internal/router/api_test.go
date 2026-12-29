// API integration tests — the README "Test Cases Checklist" run end to end.
//
// Each run starts a throwaway PostgreSQL 16 (embedded-postgres downloads and
// caches the binaries on first use, so no Docker or local install is needed),
// loads docs/schema.sql and data/seed.sql, and drives the real chi router
// over HTTP with a cookie jar, exactly like the browser does.
//
// Set TEST_DATABASE_URL to run against an existing empty database instead.
// Skipped with `go test -short`.
package router

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HSley13/ndhu-student-hub/internal/config"
	"github.com/HSley13/ndhu-student-hub/internal/database"
	"github.com/HSley13/ndhu-student-hub/internal/storage"
	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	testServer *httptest.Server
	testPool   *pgxpool.Pool
	testStore  *storage.Disk
)

func TestMain(m *testing.M) {
	// testing.Short() needs flags parsed; TestMain runs before that.
	if os.Getenv("TEST_DATABASE_URL") == "" && isShort() {
		os.Exit(m.Run())
	}
	os.Exit(runWithDatabase(m))
}

func isShort() bool {
	for _, a := range os.Args[1:] {
		if a == "-test.short" || a == "-test.short=true" {
			return true
		}
	}
	return false
}

func runWithDatabase(m *testing.M) int {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		pg := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
			Version(embeddedpostgres.V16).
			Port(54329).
			Database("ndhu_test").
			Logger(io.Discard))
		if err := pg.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "starting embedded postgres: %v\n", err)
			return 1
		}
		defer pg.Stop()
		dsn = "postgres://postgres:postgres@localhost:54329/ndhu_test?sslmode=disable"
	}

	pool, err := database.Connect(dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connecting: %v\n", err)
		return 1
	}
	defer pool.Close()
	testPool = pool

	// Load the same files docker-compose mounts into initdb.d
	for _, f := range []string{"../../../docs/schema.sql", "../../../data/seed.sql", "../../../data/prerequisites.sql"} {
		sql, err := os.ReadFile(filepath.Clean(f))
		if err != nil {
			fmt.Fprintf(os.Stderr, "reading %s: %v\n", f, err)
			return 1
		}
		// Exec without args uses the simple protocol, which allows
		// multiple statements per call.
		if _, err := pool.Exec(context.Background(), string(sql)); err != nil {
			fmt.Fprintf(os.Stderr, "loading %s: %v\n", f, err)
			return 1
		}
	}

	cfg := &config.Config{
		JWTSecret:   "test-secret",
		JWTExpiry:   time.Hour,
		FrontendURL: "http://localhost:5173",
	}
	store, err := storage.NewDisk(filepath.Join(os.TempDir(), fmt.Sprintf("ndhu-test-uploads-%d", os.Getpid())))
	if err != nil {
		fmt.Fprintf(os.Stderr, "creating upload dir: %v\n", err)
		return 1
	}
	defer os.RemoveAll(store.Dir)
	testStore = store
	testServer = httptest.NewServer(New(pool, cfg, store))
	defer testServer.Close()

	return m.Run()
}

// ---- tiny HTTP client helpers ----

type client struct {
	t    *testing.T
	http *http.Client
}

// newClient returns a client with its own cookie jar (= one browser session).
func newClient(t *testing.T) *client {
	t.Helper()
	if testServer == nil {
		t.Skip("integration tests skipped (-short)")
	}
	jar, _ := cookiejar.New(nil)
	return &client{t: t, http: &http.Client{Jar: jar}}
}

// do sends a JSON request and decodes the JSON response into out (if non-nil).
func (c *client) do(method, path string, body interface{}, out interface{}) int {
	c.t.Helper()
	var buf io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		buf = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, testServer.URL+"/api/v1"+path, buf)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			c.t.Fatalf("%s %s: decoding %q: %v", method, path, raw, err)
		}
	}
	return resp.StatusCode
}

func (c *client) expect(want int, method, path string, body, out interface{}) {
	c.t.Helper()
	if got := c.do(method, path, body, out); got != want {
		c.t.Fatalf("%s %s: status %d, want %d", method, path, got, want)
	}
}

var userSeq = time.Now().UnixNano() % 1_000_000

// studentEmail builds a valid, unique student-ID address. Department code
// 99 isn't one of ours, so these students start with no department.
func studentEmail(n int64) string {
	n %= 16_000
	return fmt.Sprintf("4%03d99%d%02d@gms.ndhu.edu.tw", 100+n/1000, n/100%10, n%100)
}

// registered returns a logged-in client for a fresh unique student.
func registered(t *testing.T) (*client, map[string]interface{}) {
	t.Helper()
	c := newClient(t)
	userSeq++
	var user map[string]interface{}
	c.expect(http.StatusCreated, "POST", "/auth/register", map[string]interface{}{
		"email":    studentEmail(userSeq),
		"username": fmt.Sprintf("student%d", userSeq),
		"password": "correct-horse",
	}, &user)
	return c, user
}

// ---- Authentication ----

func TestAuth(t *testing.T) {
	c := newClient(t)
	userSeq++
	email := studentEmail(userSeq)
	reg := map[string]interface{}{
		"email": email, "username": fmt.Sprintf("auth%d", userSeq),
		"password": "correct-horse", "department_id": "CSIE", "year_of_study": 3,
	}

	var user map[string]interface{}
	c.expect(http.StatusCreated, "POST", "/auth/register", reg, &user)
	if user["department_id"] != "CSIE" || user["display_name"] != reg["username"] {
		t.Errorf("unexpected user: %v", user)
	}
	if _, leaked := user["password_hash"]; leaked {
		t.Error("password hash leaked in response")
	}

	t.Run("only student-ID addresses accepted", func(t *testing.T) {
		for _, email := range []string{
			"x@gmail.com",
			"411321001@gmail.com",        // wrong domain
			"chen.wei@gms.ndhu.edu.tw",   // staff-style name
			"41132100@gms.ndhu.edu.tw",   // 8 characters
			"4113210012@gms.ndhu.edu.tw", // 10 characters
			"511321001@gms.ndhu.edu.tw",  // 5 is not a degree digit
		} {
			bad := map[string]interface{}{"email": email, "username": "x", "password": "correct-horse"}
			if got := newClient(t).do("POST", "/auth/register", bad, nil); got != http.StatusBadRequest {
				t.Errorf("%s: status %d, want 400", email, got)
			}
		}
	})
	t.Run("student ID fills department, degree, and entry year", func(t *testing.T) {
		cases := []struct {
			email, dept, degree string
			entry               float64
		}{
			{"411221042@gms.ndhu.edu.tw", "CSIE", "bachelor", 112}, // CSIE = 21
			{"611336105@gms.ndhu.edu.tw", "FIN", "master", 113},    // FIN = 36
			{"811432101@gms.ndhu.edu.tw", "BM", "phd", 114},        // BM = 32
			{"41133B101@gms.ndhu.edu.tw", "", "bachelor", 113},     // lettered code, not ours
		}
		for i, tc := range cases {
			var u map[string]interface{}
			newClient(t).expect(http.StatusCreated, "POST", "/auth/register", map[string]interface{}{
				"email": tc.email, "username": fmt.Sprintf("idcase%d_%d", userSeq, i), "password": "correct-horse",
			}, &u)
			dept, _ := u["department_id"].(string)
			if dept != tc.dept || u["degree_level"] != tc.degree || u["entry_year"] != tc.entry {
				t.Errorf("%s → dept %q degree %v entry %v", tc.email, dept, u["degree_level"], u["entry_year"])
			}
			if u["email"] != strings.ToLower(tc.email) {
				t.Errorf("email should be stored lowercase: %v", u["email"])
			}
		}
	})
	t.Run("duplicate email conflicts", func(t *testing.T) {
		newClient(t).expect(http.StatusConflict, "POST", "/auth/register", reg, nil)
	})
	t.Run("wrong password unauthorized", func(t *testing.T) {
		newClient(t).expect(http.StatusUnauthorized, "POST", "/auth/login",
			map[string]string{"email": email, "password": "wrong-password"}, nil)
	})
	t.Run("protected route without JWT unauthorized", func(t *testing.T) {
		newClient(t).expect(http.StatusUnauthorized, "GET", "/auth/me", nil, nil)
	})
	t.Run("login sets cookie and me works", func(t *testing.T) {
		lc := newClient(t)
		lc.expect(http.StatusOK, "POST", "/auth/login",
			map[string]string{"email": email, "password": "correct-horse"}, nil)
		var me map[string]interface{}
		lc.expect(http.StatusOK, "GET", "/auth/me", nil, &me)
		if me["email"] != email {
			t.Errorf("me = %v", me)
		}
		lc.expect(http.StatusOK, "POST", "/auth/logout", nil, nil)
		lc.expect(http.StatusUnauthorized, "GET", "/auth/me", nil, nil)
	})
	t.Run("language preference", func(t *testing.T) {
		var u map[string]interface{}
		c.expect(http.StatusOK, "PUT", "/users/me/language", map[string]string{"language": "zh"}, &u)
		if u["preferred_language"] != "zh" {
			t.Errorf("language = %v", u["preferred_language"])
		}
		c.expect(http.StatusBadRequest, "PUT", "/users/me/language", map[string]string{"language": "fr"}, nil)
	})
}

// ---- Course Browser ----

func TestCourseBrowser(t *testing.T) {
	c := newClient(t)

	var depts []map[string]interface{}
	c.expect(http.StatusOK, "GET", "/departments", nil, &depts)
	if len(depts) != 3 {
		t.Errorf("got %d departments, want 3", len(depts))
	}

	var programs []map[string]interface{}
	c.expect(http.StatusOK, "GET", "/departments/CSIE/programs", nil, &programs)
	// 3 required programs + the 112-113 tracks (2) + the 114+ track
	if len(programs) != 6 {
		t.Errorf("got %d CSIE programs, want 6", len(programs))
	}

	var courses []map[string]interface{}
	c.expect(http.StatusOK, "GET", "/programs/CSIE_FUND/courses", nil, &courses)
	if len(courses) != 9 {
		t.Errorf("got %d CSIE_FUND courses, want 9", len(courses))
	}
	if courses[0]["name_zh"] == "" || courses[0]["name_en"] == "" {
		t.Error("course names should be bilingual")
	}

	var all []map[string]interface{}
	c.expect(http.StatusOK, "GET", "/courses", nil, &all)
	// 152 from data/ndhu_curricula.json + 55 in the 114+ CSIE track
	if len(all) != 207 {
		t.Errorf("got %d courses, want 207", len(all))
	}

	var search []map[string]interface{}
	c.expect(http.StatusOK, "GET", "/courses?q=資料結構", nil, &search)
	if len(search) == 0 {
		t.Error("Chinese name search returned nothing")
	}

	var detail map[string]interface{}
	c.expect(http.StatusOK, "GET", "/courses/csie_202", nil, &detail)
	if detail["credits"].(float64) != 3 || detail["typical_year"].(float64) != 2 {
		t.Errorf("unexpected course detail: %v", detail)
	}
	c.expect(http.StatusNotFound, "GET", "/courses/NOPE_999", nil, nil)
	c.expect(http.StatusBadRequest, "GET", "/courses?year=abc", nil, nil)
}

// ---- Academic Progress ----

func TestAcademicProgress(t *testing.T) {
	c, _ := registered(t)

	var enrollment map[string]interface{}
	c.expect(http.StatusCreated, "POST", "/enrollments", map[string]string{"program_id": "CSIE_FUND"}, &enrollment)
	c.expect(http.StatusConflict, "POST", "/enrollments", map[string]string{"program_id": "CSIE_FUND"}, nil)
	c.expect(http.StatusNotFound, "POST", "/enrollments", map[string]string{"program_id": "NOPE"}, nil)
	id := int(enrollment["enrollment_id"].(float64))

	var comp map[string]interface{}
	c.expect(http.StatusCreated, "POST", "/completions",
		map[string]string{"course_code": "MATH_101", "status": "completed", "grade": "A"}, &comp)
	c.expect(http.StatusCreated, "POST", "/completions",
		map[string]string{"course_code": "CSIE_101", "status": "completed"}, nil)
	c.expect(http.StatusCreated, "POST", "/completions",
		map[string]string{"course_code": "MATH_102", "status": "in_progress"}, nil)
	c.expect(http.StatusConflict, "POST", "/completions",
		map[string]string{"course_code": "MATH_101", "status": "planned"}, nil)
	c.expect(http.StatusNotFound, "POST", "/completions",
		map[string]string{"course_code": "NOPE_1", "status": "planned"}, nil)

	var progress map[string]interface{}
	c.expect(http.StatusOK, "GET", fmt.Sprintf("/enrollments/%d/progress", id), nil, &progress)
	// CSIE_FUND requires 23 credits; MATH_101 + CSIE_101 = 6 earned
	if progress["earned_credits"].(float64) != 6 || progress["target_credits"].(float64) != 23 ||
		progress["in_progress_courses"].(float64) != 1 {
		t.Errorf("unexpected progress: %v", progress)
	}

	// Removing a completion recalculates progress
	compID := int(comp["completion_id"].(float64))
	c.expect(http.StatusOK, "DELETE", fmt.Sprintf("/completions/%d", compID), nil, nil)
	c.expect(http.StatusOK, "GET", fmt.Sprintf("/enrollments/%d/progress", id), nil, &progress)
	if progress["earned_credits"].(float64) != 3 {
		t.Errorf("earned after removal = %v, want 3", progress["earned_credits"])
	}

	// Another student can't see this enrollment
	other, _ := registered(t)
	other.expect(http.StatusNotFound, "GET", fmt.Sprintf("/enrollments/%d/progress", id), nil, nil)
}

// ---- Community Board ----

func TestCommunityBoard(t *testing.T) {
	author, user := registered(t)
	viewer := newClient(t)

	var cats []map[string]interface{}
	viewer.expect(http.StatusOK, "GET", "/categories", nil, &cats)
	if len(cats) != 6 || cats[0]["name_zh"] == "" {
		t.Fatalf("categories = %v", cats)
	}

	var anon, public map[string]interface{}
	author.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
		"category_id": 4, "title": "Secret", "body": "...", "is_anonymous": true,
	}, &anon)
	if anon["author"] != nil {
		t.Errorf("anonymous post leaked author: %v", anon["author"])
	}
	author.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
		"category_id": 3, "title": "Hello", "body": "First!", "course_code": "CSIE_202",
	}, &public)
	if public["author"].(map[string]interface{})["username"] != user["username"] {
		t.Errorf("public post author = %v", public["author"])
	}

	postID := int(public["post_id"].(float64))
	var top map[string]interface{}
	author.expect(http.StatusCreated, "POST", fmt.Sprintf("/posts/%d/comments", postID),
		map[string]interface{}{"body": "top-level"}, &top)
	topID := int(top["comment_id"].(float64))
	var reply map[string]interface{}
	author.expect(http.StatusCreated, "POST", fmt.Sprintf("/posts/%d/comments", postID),
		map[string]interface{}{"body": "reply", "parent_comment_id": topID, "is_anonymous": true}, &reply)
	if int(reply["parent_comment_id"].(float64)) != topID {
		t.Errorf("parent_comment_id = %v", reply["parent_comment_id"])
	}

	t.Run("reply parent must be on same post", func(t *testing.T) {
		anonID := int(anon["post_id"].(float64))
		author.expect(http.StatusBadRequest, "POST", fmt.Sprintf("/posts/%d/comments", anonID),
			map[string]interface{}{"body": "x", "parent_comment_id": topID}, nil)
	})

	t.Run("likes", func(t *testing.T) {
		fan, _ := registered(t)
		other, _ := registered(t)
		path := fmt.Sprintf("/likes/post/%d", postID)
		newClient(t).expect(http.StatusUnauthorized, "PUT", path, nil, nil)

		var res map[string]interface{}
		fan.expect(http.StatusCreated, "PUT", path, nil, &res)
		fan.expect(http.StatusOK, "PUT", path, nil, &res) // liking twice is a no-op
		other.expect(http.StatusCreated, "PUT", path, nil, &res)
		if res["like_count"].(float64) != 2 || res["liked"] != true {
			t.Errorf("after two fans: %v", res)
		}

		var p map[string]interface{}
		fan.expect(http.StatusOK, "GET", fmt.Sprintf("/posts/%d", postID), nil, &p)
		if p["like_count"].(float64) != 2 || p["liked"] != true {
			t.Errorf("like_count=%v liked=%v", p["like_count"], p["liked"])
		}
		newClient(t).expect(http.StatusOK, "GET", fmt.Sprintf("/posts/%d", postID), nil, &p)
		if p["liked"] != false {
			t.Error("a logged-out viewer hasn't liked it")
		}

		fan.expect(http.StatusOK, "DELETE", path, nil, &res)
		if res["like_count"].(float64) != 1 || res["liked"] != false {
			t.Errorf("after unlike: %v", res)
		}
		fan.expect(http.StatusNotFound, "DELETE", path, nil, nil)

		// Comments can be liked too; bad targets are rejected
		fan.expect(http.StatusCreated, "PUT", fmt.Sprintf("/likes/comment/%d", int(reply["comment_id"].(float64))), nil, nil)
		fan.expect(http.StatusNotFound, "PUT", "/likes/post/999999", nil, nil)
		fan.expect(http.StatusBadRequest, "PUT", fmt.Sprintf("/likes/review/%d", postID), nil, nil)
		fan.expect(http.StatusBadRequest, "PUT", "/likes/post/abc", nil, nil)
	})

	t.Run("top sorts by likes", func(t *testing.T) {
		var board struct {
			Posts []map[string]interface{} `json:"posts"`
		}
		viewer.expect(http.StatusOK, "GET", "/posts?sort=top&limit=50", nil, &board)
		for i := 1; i < len(board.Posts); i++ {
			if board.Posts[i]["like_count"].(float64) > board.Posts[i-1]["like_count"].(float64) {
				t.Fatalf("not sorted by likes at %d: %v", i, board.Posts)
			}
		}
	})

	t.Run("soft delete keeps thread", func(t *testing.T) {
		author.expect(http.StatusOK, "DELETE", fmt.Sprintf("/comments/%d", topID), nil, nil)
		var p struct {
			Comments []map[string]interface{} `json:"comments"`
		}
		viewer.expect(http.StatusOK, "GET", fmt.Sprintf("/posts/%d", postID), nil, &p)
		if len(p.Comments) != 2 || p.Comments[0]["is_deleted"] != true || p.Comments[0]["body"] != "" {
			t.Errorf("comments after delete = %v", p.Comments)
		}

		author.expect(http.StatusOK, "DELETE", fmt.Sprintf("/posts/%d", postID), nil, nil)
		viewer.expect(http.StatusNotFound, "GET", fmt.Sprintf("/posts/%d", postID), nil, nil)
		var deleted bool
		if err := testPool.QueryRow(context.Background(),
			`SELECT is_deleted FROM post WHERE post_id = $1`, postID).Scan(&deleted); err != nil || !deleted {
			t.Errorf("post row should still exist with is_deleted=true (err=%v)", err)
		}
	})

	t.Run("reports", func(t *testing.T) {
		reporter, _ := registered(t)
		anonID := int(anon["post_id"].(float64))
		rep := map[string]interface{}{"target_type": "post", "target_id": anonID, "reason": "spam"}
		reporter.expect(http.StatusCreated, "POST", "/reports", rep, nil)
		reporter.expect(http.StatusConflict, "POST", "/reports", rep, nil)
		rep["reason"] = "bogus"
		reporter.expect(http.StatusBadRequest, "POST", "/reports", rep, nil)
	})
}

// ---- Course Reviews ----

func TestCourseReviews(t *testing.T) {
	a, _ := registered(t)
	b, _ := registered(t)

	review := map[string]interface{}{"rating": 5, "difficulty": 4, "workload": 3, "body": "很好的課"}
	var created map[string]interface{}
	a.expect(http.StatusCreated, "POST", "/courses/CSIE_305/reviews", review, &created)
	a.expect(http.StatusConflict, "POST", "/courses/CSIE_305/reviews", review, nil)
	b.expect(http.StatusCreated, "POST", "/courses/CSIE_305/reviews",
		map[string]interface{}{"rating": 3, "difficulty": 2, "workload": 1, "is_anonymous": true}, nil)
	b.expect(http.StatusBadRequest, "POST", "/courses/CSIE_304/reviews",
		map[string]interface{}{"rating": 6, "difficulty": 2, "workload": 1}, nil)
	b.expect(http.StatusNotFound, "POST", "/courses/NOPE_1/reviews", review, nil)

	var list struct {
		Summary map[string]interface{}   `json:"summary"`
		Reviews []map[string]interface{} `json:"reviews"`
	}
	newClient(t).expect(http.StatusOK, "GET", "/courses/CSIE_305/reviews", nil, &list)
	if list.Summary["review_count"].(float64) != 2 || list.Summary["avg_rating"].(float64) != 4 {
		t.Errorf("summary = %v", list.Summary)
	}

	var updated map[string]interface{}
	a.expect(http.StatusOK, "PUT", fmt.Sprintf("/reviews/%d", int(created["review_id"].(float64))),
		map[string]interface{}{"rating": 4}, &updated)
	if updated["rating"].(float64) != 4 || updated["difficulty"].(float64) != 4 {
		t.Errorf("partial update = %v", updated)
	}
	b.expect(http.StatusNotFound, "DELETE", fmt.Sprintf("/reviews/%d", int(created["review_id"].(float64))), nil, nil)

	t.Run("grade is optional and can be removed again", func(t *testing.T) {
		path := fmt.Sprintf("/reviews/%d", int(created["review_id"].(float64)))
		if created["grade_received"] != nil {
			t.Errorf("no grade given, got %v", created["grade_received"])
		}
		var r map[string]interface{}
		a.expect(http.StatusOK, "PUT", path, map[string]interface{}{"grade_received": "A-", "semester_taken": "113-1"}, &r)
		if r["grade_received"] != "A-" {
			t.Errorf("grade = %v", r["grade_received"])
		}
		a.expect(http.StatusOK, "PUT", path, map[string]interface{}{"rating": 5}, &r)
		if r["grade_received"] != "A-" {
			t.Errorf("omitting the grade must keep it, got %v", r["grade_received"])
		}
		a.expect(http.StatusOK, "PUT", path, map[string]interface{}{"grade_received": ""}, &r)
		if r["grade_received"] != nil || r["semester_taken"] != "113-1" {
			t.Errorf("empty grade should clear only the grade: %v", r)
		}
	})
}

// ---- Course equivalence ----

// Completing BM_E111 ("Statistics II", Strategy & Marketing track) must also
// count for BM_E201 ("Statistics II", Supply Chain track) — e.g. for a
// student who took it before settling on the Supply Chain track.
func TestEquivalentCoursesCountInEveryProgram(t *testing.T) {
	c, _ := registered(t)

	var scd map[string]interface{}
	c.expect(http.StatusCreated, "POST", "/enrollments", map[string]string{"program_id": "BM_TRACK_SCD"}, &scd)
	c.expect(http.StatusCreated, "POST", "/completions",
		map[string]string{"course_code": "BM_E111", "status": "completed"}, nil)
	c.expect(http.StatusCreated, "POST", "/completions",
		map[string]string{"course_code": "BM_E202", "status": "planned"}, nil)
	// An in-progress record on the equivalent must not downgrade "completed"
	c.expect(http.StatusCreated, "POST", "/completions",
		map[string]string{"course_code": "BM_E201", "status": "in_progress"}, nil)

	var p map[string]interface{}
	c.expect(http.StatusOK, "GET", fmt.Sprintf("/enrollments/%d/progress", int(scd["enrollment_id"].(float64))), nil, &p)
	if p["earned_credits"].(float64) != 3 || p["completed_courses"].(float64) != 1 ||
		p["in_progress_courses"].(float64) != 0 || p["planned_courses"].(float64) != 1 {
		t.Errorf("BM_TRACK_SCD progress = %v", p)
	}

	var course map[string]interface{}
	c.expect(http.StatusOK, "GET", "/courses/BM_E111", nil, &course)
	if codes, _ := course["equivalent_codes"].([]interface{}); len(codes) != 1 || codes[0] != "BM_E201" {
		t.Errorf("BM_E111 equivalent_codes = %v, want [BM_E201]", course["equivalent_codes"])
	}
	var plain map[string]interface{}
	c.expect(http.StatusOK, "GET", "/courses/CSIE_202", nil, &plain)
	if codes, ok := plain["equivalent_codes"].([]interface{}); !ok || len(codes) != 0 {
		t.Errorf("CSIE_202 equivalent_codes = %v, want []", plain["equivalent_codes"])
	}

	// Equivalence stays within a department: same-name courses elsewhere don't count
	var n int
	if err := testPool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM course_equivalence WHERE course_id <> equivalent_course_id`).Scan(&n); err != nil || n != 50 {
		t.Errorf("non-trivial equivalence pairs = %d (err %v), want 50 (25 pairs, both directions)", n, err)
	}
}

// ---- Hashtags ----

func TestHashtags(t *testing.T) {
	c, _ := registered(t)
	userSeq++
	tag := fmt.Sprintf("exam%d", userSeq) // unique per run, so counts are exact

	var a, b map[string]interface{}
	c.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
		"category_id": 1, "title": "Midterm #" + tag, "body": "Good luck #期中考 #" + strings.ToUpper(tag),
	}, &a)
	c.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
		"category_id": 2, "title": "Another", "body": "also #" + tag + " and `#notatag`",
	}, &b)
	if got := fmt.Sprint(a["hashtags"]); got != fmt.Sprintf("[%s 期中考]", tag) {
		t.Errorf("hashtags = %s", got)
	}

	tagged := func(tagParam string) []map[string]interface{} {
		var board struct {
			Posts []map[string]interface{} `json:"posts"`
		}
		newClient(t).expect(http.StatusOK, "GET", "/posts?tag="+url.QueryEscape(tagParam), nil, &board)
		return board.Posts
	}
	if n := len(tagged("#" + strings.ToUpper(tag))); n != 2 {
		t.Errorf("posts tagged %s = %d, want 2 (case-insensitive, # optional)", tag, n)
	}

	t.Run("editing re-tags the post", func(t *testing.T) {
		var p map[string]interface{}
		c.expect(http.StatusOK, "PUT", fmt.Sprintf("/posts/%d", int(b["post_id"].(float64))),
			map[string]string{"body": "changed my mind #other" + tag}, &p)
		if fmt.Sprint(p["hashtags"]) != fmt.Sprintf("[other%s]", tag) {
			t.Errorf("after edit: %v", p["hashtags"])
		}
		if n := len(tagged(tag)); n != 1 {
			t.Errorf("posts tagged %s after edit = %d, want 1", tag, n)
		}
	})

	t.Run("trending counts live posts", func(t *testing.T) {
		var trending []map[string]interface{}
		newClient(t).expect(http.StatusOK, "GET", "/hashtags/trending?limit=50", nil, &trending)
		counts := map[string]float64{}
		for _, h := range trending {
			counts[h["name"].(string)] = h["post_count"].(float64)
		}
		if counts[tag] != 1 || counts["other"+tag] != 1 {
			t.Errorf("trending = %v", trending)
		}
		c.expect(http.StatusOK, "DELETE", fmt.Sprintf("/posts/%d", int(a["post_id"].(float64))), nil, nil)
		newClient(t).expect(http.StatusOK, "GET", "/hashtags/trending?limit=50", nil, &trending)
		for _, h := range trending {
			if h["name"] == tag {
				t.Errorf("deleted posts must not count: %v", h)
			}
		}
	})
}
