package router

import (
	"fmt"
	"net/http"
	"testing"
)

func TestBookmarks(t *testing.T) {
	author, _ := registered(t)
	var a, b map[string]interface{}
	author.expect(http.StatusCreated, "POST", "/posts",
		map[string]interface{}{"category_id": 1, "title": "Bookmark me A", "body": "a"}, &a)
	author.expect(http.StatusCreated, "POST", "/posts",
		map[string]interface{}{"category_id": 1, "title": "Bookmark me B", "body": "b"}, &b)
	aID, bID := int(a["post_id"].(float64)), int(b["post_id"].(float64))

	reader, _ := registered(t)
	newClient(t).expect(http.StatusUnauthorized, "PUT", fmt.Sprintf("/bookmarks/%d", aID), nil, nil)

	t.Run("save is idempotent", func(t *testing.T) {
		reader.expect(http.StatusCreated, "PUT", fmt.Sprintf("/bookmarks/%d", aID), nil, nil)
		reader.expect(http.StatusOK, "PUT", fmt.Sprintf("/bookmarks/%d", aID), nil, nil)
		reader.expect(http.StatusCreated, "PUT", fmt.Sprintf("/bookmarks/%d", bID), nil, nil)
		reader.expect(http.StatusNotFound, "PUT", "/bookmarks/999999", nil, nil)
		reader.expect(http.StatusBadRequest, "PUT", "/bookmarks/abc", nil, nil)
	})

	t.Run("listed newest first and flagged on posts", func(t *testing.T) {
		var saved []map[string]interface{}
		reader.expect(http.StatusOK, "GET", "/bookmarks", nil, &saved)
		if len(saved) != 2 || saved[0]["title"] != "Bookmark me B" || saved[0]["is_bookmarked"] != true {
			t.Errorf("bookmarks = %v", saved)
		}
		var post map[string]interface{}
		reader.expect(http.StatusOK, "GET", fmt.Sprintf("/posts/%d", aID), nil, &post)
		if post["is_bookmarked"] != true {
			t.Error("post should be flagged as bookmarked for the reader")
		}
		author.expect(http.StatusOK, "GET", fmt.Sprintf("/posts/%d", aID), nil, &post)
		if post["is_bookmarked"] != false {
			t.Error("bookmarks are per user: the author hasn't saved it")
		}
	})

	t.Run("deleted posts disappear from saved list", func(t *testing.T) {
		author.expect(http.StatusOK, "DELETE", fmt.Sprintf("/posts/%d", bID), nil, nil)
		var saved []map[string]interface{}
		reader.expect(http.StatusOK, "GET", "/bookmarks", nil, &saved)
		if len(saved) != 1 || saved[0]["title"] != "Bookmark me A" {
			t.Errorf("bookmarks after delete = %v", saved)
		}
	})

	t.Run("remove", func(t *testing.T) {
		reader.expect(http.StatusOK, "DELETE", fmt.Sprintf("/bookmarks/%d", aID), nil, nil)
		reader.expect(http.StatusNotFound, "DELETE", fmt.Sprintf("/bookmarks/%d", aID), nil, nil)
		var saved []map[string]interface{}
		reader.expect(http.StatusOK, "GET", "/bookmarks", nil, &saved)
		if len(saved) != 0 {
			t.Errorf("bookmarks after removal = %v", saved)
		}
	})
}
