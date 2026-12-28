package router

import (
	"net/http"
	"testing"
)

func TestFollowCourses(t *testing.T) {
	c, _ := registered(t)
	newClient(t).expect(http.StatusUnauthorized, "PUT", "/courses/CSIE_202/follow", nil, nil)

	c.expect(http.StatusCreated, "PUT", "/courses/csie_202/follow", nil, nil)
	c.expect(http.StatusOK, "PUT", "/courses/CSIE_202/follow", nil, nil) // idempotent
	c.expect(http.StatusCreated, "PUT", "/courses/MATH_101/follow", nil, nil)
	c.expect(http.StatusNotFound, "PUT", "/courses/NOPE_1/follow", nil, nil)

	var follows []map[string]interface{}
	c.expect(http.StatusOK, "GET", "/follows", nil, &follows)
	// Curriculum order: MATH_101 (year 1) before CSIE_202 (year 2)
	if len(follows) != 2 || follows[0]["course_code"] != "MATH_101" || follows[1]["course_code"] != "CSIE_202" {
		t.Errorf("follows = %v", follows)
	}

	c.expect(http.StatusOK, "DELETE", "/courses/CSIE_202/follow", nil, nil)
	c.expect(http.StatusNotFound, "DELETE", "/courses/CSIE_202/follow", nil, nil)
	c.expect(http.StatusOK, "GET", "/follows", nil, &follows)
	if len(follows) != 1 {
		t.Errorf("follows after unfollow = %v", follows)
	}

	other, _ := registered(t)
	other.expect(http.StatusOK, "GET", "/follows", nil, &follows)
	if len(follows) != 0 {
		t.Errorf("follows are per user, got %v", follows)
	}
}

func TestFeed(t *testing.T) {
	follower, _ := registered(t)
	follower.expect(http.StatusCreated, "PUT", "/courses/CSIE_E204/follow", nil, nil) // Database Systems

	var empty []map[string]interface{}
	follower.expect(http.StatusOK, "GET", "/feed", nil, &empty)
	if len(empty) != 0 {
		t.Fatalf("feed before any activity = %v", empty)
	}

	other, _ := registered(t)
	other.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
		"category_id": 5, "title": "DB project partners?", "body": "...", "course_code": "CSIE_E204",
	}, nil)
	other.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
		"category_id": 5, "title": "Unrelated course post", "body": "...", "course_code": "CSIE_202",
	}, nil)
	other.expect(http.StatusCreated, "POST", "/courses/CSIE_E204/reviews", map[string]interface{}{
		"rating": 5, "difficulty": 3, "workload": 4, "body": "Great course", "is_anonymous": true,
	}, nil)
	// The follower's own activity doesn't show up in their feed
	follower.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
		"category_id": 5, "title": "My own DB post", "body": "...", "course_code": "CSIE_E204",
	}, nil)

	var feed []struct {
		Kind       string  `json:"kind"`
		CourseCode string  `json:"course_code"`
		Title      string  `json:"title"`
		Rating     *int    `json:"rating"`
		Author     *string `json:"author"`
	}
	follower.expect(http.StatusOK, "GET", "/feed", nil, &feed)
	if len(feed) != 2 {
		t.Fatalf("feed = %+v, want the other student's post and review only", feed)
	}
	// Newest first: the review was written after the post
	if feed[0].Kind != "review" || feed[0].Rating == nil || *feed[0].Rating != 5 || feed[0].Author != nil {
		t.Errorf("first item = %+v, want the anonymous 5-star review", feed[0])
	}
	if feed[1].Kind != "post" || feed[1].Title != "DB project partners?" || feed[1].Author == nil {
		t.Errorf("second item = %+v", feed[1])
	}

	var limited []map[string]interface{}
	follower.expect(http.StatusOK, "GET", "/feed?limit=1", nil, &limited)
	if len(limited) != 1 {
		t.Errorf("limit=1 returned %d items", len(limited))
	}
	newClient(t).expect(http.StatusUnauthorized, "GET", "/feed", nil, nil)
}
