package router

import (
	"fmt"
	"net/http"
	"testing"
)

func TestStudentCategories(t *testing.T) {
	newClient(t).expect(http.StatusUnauthorized, "POST", "/categories",
		map[string]string{"name_en": "Nope"}, nil)

	c, _ := registered(t)
	userSeq++
	seq := userSeq
	name := fmt.Sprintf("Basketball %d", seq)

	var cat map[string]interface{}
	c.expect(http.StatusCreated, "POST", "/categories",
		map[string]string{"name_en": name, "description": "  pickup games  "}, &cat)
	if cat["name_zh"] != name || cat["description_en"] != "pickup games" {
		t.Errorf("a single name should be used for both languages: %v", cat)
	}
	catID := int(cat["category_id"].(float64))

	t.Run("names are unique ignoring case", func(t *testing.T) {
		other, _ := registered(t)
		other.expect(http.StatusConflict, "POST", "/categories",
			map[string]string{"name_en": fmt.Sprintf("BASKETBALL %d", seq)}, nil)
	})
	t.Run("validation", func(t *testing.T) {
		c.expect(http.StatusBadRequest, "POST", "/categories", map[string]string{"name_en": "   "}, nil)
		c.expect(http.StatusBadRequest, "POST", "/categories",
			map[string]string{"name_en": "This category name is far too long to fit"}, nil)
	})
	t.Run("listed and usable for posts", func(t *testing.T) {
		var cats []map[string]interface{}
		newClient(t).expect(http.StatusOK, "GET", "/categories", nil, &cats)
		found := false
		for _, c := range cats {
			found = found || int(c["category_id"].(float64)) == catID
		}
		if !found || int(cats[0]["category_id"].(float64)) != 1 {
			t.Errorf("built-in categories first, new one listed: %v", cats)
		}
		c.expect(http.StatusCreated, "POST", "/posts",
			map[string]interface{}{"category_id": catID, "title": "Friday game?", "body": "7pm"}, nil)
	})
	t.Run("at most 3 a day", func(t *testing.T) {
		spammer, _ := registered(t)
		for i := 0; i < 3; i++ {
			spammer.expect(http.StatusCreated, "POST", "/categories",
				map[string]string{"name_en": fmt.Sprintf("Spam %d-%d", userSeq, i)}, nil)
		}
		spammer.expect(http.StatusTooManyRequests, "POST", "/categories",
			map[string]string{"name_en": fmt.Sprintf("Spam %d-3", userSeq)}, nil)
	})

	t.Run("only moderators delete, moving posts first", func(t *testing.T) {
		path := fmt.Sprintf("/categories/%d", catID)
		c.expect(http.StatusForbidden, "DELETE", path, nil, nil)

		mod, _ := moderator(t)
		mod.expect(http.StatusConflict, "DELETE", path, nil, nil) // has a post
		mod.expect(http.StatusBadRequest, "DELETE", path+fmt.Sprintf("?move_to=%d", catID), nil, nil)
		mod.expect(http.StatusBadRequest, "DELETE", path+"?move_to=999999", nil, nil)

		var res map[string]interface{}
		mod.expect(http.StatusOK, "DELETE", path+"?move_to=1", nil, &res)
		if res["moved_posts"].(float64) != 1 {
			t.Errorf("moved = %v", res)
		}
		var board struct {
			Posts []map[string]interface{} `json:"posts"`
		}
		newClient(t).expect(http.StatusOK, "GET", "/posts?category_id=1&q=Friday", nil, &board)
		if len(board.Posts) != 1 {
			t.Errorf("moved post should be in category 1: %v", board.Posts)
		}
		mod.expect(http.StatusNotFound, "DELETE", path, nil, nil)
	})
}
