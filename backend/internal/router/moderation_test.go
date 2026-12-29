package router

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"testing"
)

// moderator returns a logged-in client whose account has is_moderator set.
func moderator(t *testing.T) (*client, int) {
	t.Helper()
	c, user := registered(t)
	id := int(user["user_id"].(float64))
	setModerator(t, id, true)
	return c, id
}

func setModerator(t *testing.T, userID int, on bool) {
	t.Helper()
	if _, err := testPool.Exec(context.Background(),
		`UPDATE "user" SET is_moderator = $2 WHERE user_id = $1`, userID, on); err != nil {
		t.Fatal(err)
	}
}

// queueItem finds the queue entry for one target, or nil.
func queueItem(t *testing.T, mod *client, targetType string, targetID int) map[string]interface{} {
	t.Helper()
	var queue []map[string]interface{}
	mod.expect(http.StatusOK, "GET", "/moderation/reports", nil, &queue)
	for _, it := range queue {
		if it["target_type"] == targetType && int(it["target_id"].(float64)) == targetID {
			return it
		}
	}
	return nil
}

func TestModerationAccess(t *testing.T) {
	newClient(t).expect(http.StatusUnauthorized, "GET", "/moderation/reports", nil, nil)

	student, user := registered(t)
	if user["is_moderator"] != false {
		t.Errorf("new users must not be moderators: %v", user)
	}
	student.expect(http.StatusForbidden, "GET", "/moderation/reports", nil, nil)
	student.expect(http.StatusForbidden, "POST", "/moderation/decisions",
		map[string]interface{}{"target_type": "post", "target_id": 1, "action": "remove"}, nil)

	mod, modID := moderator(t)
	mod.expect(http.StatusOK, "GET", "/moderation/reports", nil, nil)
	var me map[string]interface{}
	mod.expect(http.StatusOK, "GET", "/auth/me", nil, &me)
	if me["is_moderator"] != true {
		t.Errorf("/auth/me should report the moderator flag: %v", me)
	}

	// Revoking takes effect on the next request, without a new token
	setModerator(t, modID, false)
	mod.expect(http.StatusForbidden, "GET", "/moderation/reports", nil, nil)
}

func TestModerationQueueAndDecisions(t *testing.T) {
	mod, modID := moderator(t)
	author, user := registered(t)
	authorName := user["username"].(string)

	var post, comment, review map[string]interface{}
	author.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
		"category_id": 1, "title": "Buy cheap essays", "body": "spammy body", "is_anonymous": true,
	}, &post)
	postID := int(post["post_id"].(float64))
	author.expect(http.StatusCreated, "POST", fmt.Sprintf("/posts/%d/comments", postID),
		map[string]interface{}{"body": "rude comment"}, &comment)
	commentID := int(comment["comment_id"].(float64))
	author.expect(http.StatusCreated, "POST", "/courses/CSIE_401/reviews",
		map[string]interface{}{"rating": 1, "difficulty": 5, "workload": 5, "body": "fake review"}, &review)
	reviewID := int(review["review_id"].(float64))

	report := func(c *client, targetType string, id int, reason, note string) {
		body := map[string]interface{}{"target_type": targetType, "target_id": id, "reason": reason}
		if note != "" {
			body["description"] = note
		}
		c.expect(http.StatusCreated, "POST", "/reports", body, nil)
	}
	r1, _ := registered(t)
	r2, _ := registered(t)
	r3, _ := registered(t)
	report(r1, "post", postID, "spam", "selling essays")
	report(r2, "post", postID, "harassment", "  ")
	report(r3, "post", postID, "spam", "")
	report(r1, "comment", commentID, "harassment", "")
	report(r2, "review", reviewID, "misinformation", "never took it")

	t.Run("reports are grouped per target", func(t *testing.T) {
		it := queueItem(t, mod, "post", postID)
		if it == nil {
			t.Fatal("reported post missing from queue")
		}
		if it["report_count"].(float64) != 3 {
			t.Errorf("report_count = %v", it["report_count"])
		}
		if !reflect.DeepEqual(it["reasons"], []interface{}{"harassment", "spam"}) {
			t.Errorf("reasons should be distinct and sorted: %v", it["reasons"])
		}
		if !reflect.DeepEqual(it["notes"], []interface{}{"selling essays"}) {
			t.Errorf("blank notes should be dropped: %v", it["notes"])
		}
		if it["title"] != "Buy cheap essays" || it["body"] != "spammy body" || it["removed"] != false {
			t.Errorf("post content = %v", it)
		}
		// Moderators see who wrote anonymous content
		if it["author"] != authorName || it["is_anonymous"] != true {
			t.Errorf("author = %v anonymous = %v", it["author"], it["is_anonymous"])
		}

		c := queueItem(t, mod, "comment", commentID)
		if c == nil || c["title"] != "Buy cheap essays" || c["body"] != "rude comment" ||
			int(c["post_id"].(float64)) != postID {
			t.Errorf("comment item = %v", c)
		}
		rv := queueItem(t, mod, "review", reviewID)
		if rv == nil || rv["course_code"] != "CSIE_401" || rv["body"] != "fake review" {
			t.Errorf("review item = %v", rv)
		}
	})

	t.Run("bad requests", func(t *testing.T) {
		mod.expect(http.StatusBadRequest, "POST", "/moderation/decisions",
			map[string]interface{}{"target_type": "post", "target_id": postID, "action": "ban"}, nil)
		mod.expect(http.StatusBadRequest, "POST", "/moderation/decisions",
			map[string]interface{}{"target_type": "user", "target_id": postID, "action": "remove"}, nil)
		mod.expect(http.StatusNotFound, "POST", "/moderation/decisions",
			map[string]interface{}{"target_type": "post", "target_id": 999999, "action": "remove"}, nil)
	})

	t.Run("dismiss keeps the content", func(t *testing.T) {
		var res map[string]interface{}
		mod.expect(http.StatusOK, "POST", "/moderation/decisions",
			map[string]interface{}{"target_type": "comment", "target_id": commentID, "action": "dismiss"}, &res)
		if res["status"] != "dismissed" || res["reports_closed"].(float64) != 1 {
			t.Errorf("result = %v", res)
		}
		if queueItem(t, mod, "comment", commentID) != nil {
			t.Error("dismissed item should leave the queue")
		}
		var p map[string]interface{}
		newClient(t).expect(http.StatusOK, "GET", fmt.Sprintf("/posts/%d", postID), nil, &p)
		if len(p["comments"].([]interface{})) != 1 {
			t.Errorf("dismissed comment should still be visible: %v", p["comments"])
		}
		// Deciding twice finds nothing pending
		mod.expect(http.StatusNotFound, "POST", "/moderation/decisions",
			map[string]interface{}{"target_type": "comment", "target_id": commentID, "action": "remove"}, nil)
	})

	t.Run("remove hides the post and resolves every report", func(t *testing.T) {
		var res map[string]interface{}
		mod.expect(http.StatusOK, "POST", "/moderation/decisions",
			map[string]interface{}{"target_type": "post", "target_id": postID, "action": "remove"}, &res)
		if res["status"] != "resolved" || res["reports_closed"].(float64) != 3 {
			t.Errorf("result = %v", res)
		}
		newClient(t).expect(http.StatusNotFound, "GET", fmt.Sprintf("/posts/%d", postID), nil, nil)

		var mine []map[string]interface{}
		r1.expect(http.StatusOK, "GET", "/reports", nil, &mine)
		found := false
		for _, rp := range mine {
			if rp["target_type"] == "post" && int(rp["target_id"].(float64)) == postID {
				found = true
				if rp["status"] != "resolved" || rp["resolved_at"] == nil {
					t.Errorf("reporter's report = %v", rp)
				}
			}
		}
		if !found {
			t.Error("reporter should still see their resolved report")
		}

		var resolvedBy int
		var status string
		if err := testPool.QueryRow(context.Background(),
			`SELECT COUNT(DISTINCT resolved_by), MIN(status::text) FROM report
			 WHERE target_type = 'post' AND target_id = $1 AND resolved_by = $2`,
			postID, modID).Scan(&resolvedBy, &status); err != nil {
			t.Fatal(err)
		}
		if resolvedBy != 1 || status != "resolved" {
			t.Errorf("resolved_by not recorded: %d %q", resolvedBy, status)
		}
	})

	t.Run("remove deletes a review", func(t *testing.T) {
		mod.expect(http.StatusOK, "POST", "/moderation/decisions",
			map[string]interface{}{"target_type": "review", "target_id": reviewID, "action": "remove"}, nil)
		var list struct {
			Reviews []map[string]interface{} `json:"reviews"`
		}
		newClient(t).expect(http.StatusOK, "GET", "/courses/CSIE_401/reviews", nil, &list)
		for _, rv := range list.Reviews {
			if int(rv["review_id"].(float64)) == reviewID {
				t.Error("removed review is still listed")
			}
		}
	})
}

func TestModerationRemovedContentSinks(t *testing.T) {
	mod, _ := moderator(t)
	author, _ := registered(t)
	reporter, _ := registered(t)

	var post map[string]interface{}
	author.expect(http.StatusCreated, "POST", "/posts",
		map[string]interface{}{"category_id": 1, "title": "Gone soon", "body": "x"}, &post)
	postID := int(post["post_id"].(float64))
	reporter.expect(http.StatusCreated, "POST", "/reports",
		map[string]interface{}{"target_type": "post", "target_id": postID, "reason": "off_topic"}, nil)

	// The author deletes it before a moderator gets to it
	author.expect(http.StatusOK, "DELETE", fmt.Sprintf("/posts/%d", postID), nil, nil)

	var queue []map[string]interface{}
	mod.expect(http.StatusOK, "GET", "/moderation/reports", nil, &queue)
	seenRemoved := false
	for _, it := range queue {
		removed := it["removed"].(bool)
		if seenRemoved && !removed {
			t.Fatalf("live content listed after removed content: %v", queue)
		}
		seenRemoved = seenRemoved || removed
		if it["target_type"] == "post" && int(it["target_id"].(float64)) == postID && !removed {
			t.Errorf("deleted post should be flagged removed: %v", it)
		}
	}
	if !seenRemoved {
		t.Error("deleted post missing from queue")
	}

	// It can still be closed so it leaves the queue
	mod.expect(http.StatusOK, "POST", "/moderation/decisions",
		map[string]interface{}{"target_type": "post", "target_id": postID, "action": "dismiss"}, nil)
	if queueItem(t, mod, "post", postID) != nil {
		t.Error("closed item should leave the queue")
	}
}

func TestReportResolutionCheck(t *testing.T) {
	_, user := registered(t)
	userID := int(user["user_id"].(float64))

	// status and resolved_at must agree, in both directions
	for _, insert := range []string{
		`INSERT INTO report (reporter_id, target_type, target_id, reason, status)
		 VALUES ($1, 'post', 1, 'spam', 'resolved')`,
		`INSERT INTO report (reporter_id, target_type, target_id, reason, resolved_at)
		 VALUES ($1, 'post', 1, 'spam', NOW())`,
	} {
		_, err := testPool.Exec(context.Background(), insert, userID)
		if got := sqlState(err); got != "23514" {
			t.Errorf("want check_violation 23514, got %v", err)
		}
	}
}
