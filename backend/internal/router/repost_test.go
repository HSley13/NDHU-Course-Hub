package router

import (
	"fmt"
	"net/http"
	"testing"
)

func TestReposts(t *testing.T) {
	author, _ := registered(t)
	fan, _ := registered(t)
	other, _ := registered(t)

	var original map[string]interface{}
	author.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
		"category_id": 3, "title": "Best noodles near campus", "body": "a list", "is_anonymous": true,
	}, &original)
	origID := int(original["post_id"].(float64))
	repost := func(c *client, id int, body map[string]interface{}, want int) map[string]interface{} {
		var out map[string]interface{}
		c.expect(want, "POST", fmt.Sprintf("/posts/%d/repost", id), body, &out)
		return out
	}

	newClient(t).expect(http.StatusUnauthorized, "POST", fmt.Sprintf("/posts/%d/repost", origID), map[string]interface{}{}, nil)

	r1 := repost(fan, origID, map[string]interface{}{"body": "so true #noodles"}, http.StatusCreated)
	t.Run("a repost references the original", func(t *testing.T) {
		if int(r1["repost_of_id"].(float64)) != origID || r1["title"] != "" || r1["category_id"].(float64) != 3 {
			t.Errorf("repost = %v", r1)
		}
		embedded, _ := r1["repost_of"].(map[string]interface{})
		if embedded == nil || embedded["title"] != "Best noodles near campus" || embedded["author"] != nil {
			t.Errorf("embedded original (anonymous author hidden) = %v", embedded)
		}
		if fmt.Sprint(r1["hashtags"]) != "[noodles]" {
			t.Errorf("the comment's hashtags = %v", r1["hashtags"])
		}
	})

	t.Run("one live repost each, never chained", func(t *testing.T) {
		repost(fan, origID, map[string]interface{}{}, http.StatusConflict)
		r2 := repost(other, int(r1["post_id"].(float64)), map[string]interface{}{"category_id": 1}, http.StatusCreated)
		if int(r2["repost_of_id"].(float64)) != origID || r2["category_id"].(float64) != 1 {
			t.Errorf("repost of a repost should point at the original: %v", r2)
		}
		var o map[string]interface{}
		fan.expect(http.StatusOK, "GET", fmt.Sprintf("/posts/%d", origID), nil, &o)
		if o["repost_count"].(float64) != 2 || o["reposted"] != true {
			t.Errorf("original counts = %v / %v", o["repost_count"], o["reposted"])
		}
	})

	t.Run("deleting a repost undoes it", func(t *testing.T) {
		fan.expect(http.StatusOK, "DELETE", fmt.Sprintf("/posts/%d", int(r1["post_id"].(float64))), nil, nil)
		var o map[string]interface{}
		fan.expect(http.StatusOK, "GET", fmt.Sprintf("/posts/%d", origID), nil, &o)
		if o["repost_count"].(float64) != 1 || o["reposted"] != false {
			t.Errorf("after undo = %v / %v", o["repost_count"], o["reposted"])
		}
		repost(fan, origID, map[string]interface{}{}, http.StatusCreated)

		// Undo by the original's ID, without knowing the repost's own ID
		fan.expect(http.StatusOK, "DELETE", fmt.Sprintf("/posts/%d/repost", origID), nil, nil)
		fan.expect(http.StatusNotFound, "DELETE", fmt.Sprintf("/posts/%d/repost", origID), nil, nil)
		repost(fan, origID, map[string]interface{}{}, http.StatusCreated)
	})

	t.Run("reposts show on the board with the original", func(t *testing.T) {
		var board struct {
			Posts []map[string]interface{} `json:"posts"`
		}
		newClient(t).expect(http.StatusOK, "GET", "/posts?category_id=1&limit=50", nil, &board)
		found := false
		for _, p := range board.Posts {
			if o, ok := p["repost_of"].(map[string]interface{}); ok && int(o["post_id"].(float64)) == origID {
				found = true
			}
		}
		if !found {
			t.Error("repost with embedded original not on the board")
		}
	})

	t.Run("deleted originals", func(t *testing.T) {
		author.expect(http.StatusOK, "DELETE", fmt.Sprintf("/posts/%d", origID), nil, nil)
		repost(other, origID, map[string]interface{}{}, http.StatusNotFound)
		var mine struct {
			Posts []map[string]interface{} `json:"posts"`
		}
		newClient(t).expect(http.StatusOK, "GET", "/posts?category_id=3&limit=50", nil, &mine)
		for _, p := range mine.Posts {
			if p["repost_of_id"] != nil && int(p["repost_of_id"].(float64)) == origID && p["repost_of"] != nil {
				t.Errorf("a deleted original must not be embedded: %v", p)
			}
		}
	})

	t.Run("only reposts may have no title", func(t *testing.T) {
		author.expect(http.StatusBadRequest, "POST", "/posts",
			map[string]interface{}{"category_id": 1, "title": "  ", "body": "x"}, nil)
		repost(fan, 999999, map[string]interface{}{}, http.StatusNotFound)
	})
}
