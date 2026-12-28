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
