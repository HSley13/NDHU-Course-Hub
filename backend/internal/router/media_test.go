package router

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

func pngBytes(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// mp4Bytes is just an ftyp box: enough for content sniffing to say video/mp4.
func mp4Bytes() []byte {
	return append([]byte{0, 0, 0, 0x18}, []byte("ftypisom\x00\x00\x02\x00isommp41plus some frames")...)
}

// upload posts a file as multipart form data and decodes the JSON reply.
func (c *client) upload(name string, content []byte, out interface{}) int {
	c.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", name)
	fw.Write(content)
	mw.Close()
	req, _ := http.NewRequest("POST", testServer.URL+"/api/v1/uploads", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		decodeInto(c.t, resp.Body, out)
	}
	return resp.StatusCode
}

// fetch GETs a media URL (as returned by the API) and returns status, headers, body.
func (c *client) fetch(url string, header map[string]string) (int, http.Header, []byte) {
	c.t.Helper()
	req, _ := http.NewRequest("GET", testServer.URL+url, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, b
}

func TestMediaUploads(t *testing.T) {
	alice, _ := registered(t)
	bob, _ := registered(t)
	anon := newClient(t)

	if got := anon.upload("a.png", pngBytes(t), nil); got != http.StatusUnauthorized {
		t.Errorf("anonymous upload: %d", got)
	}

	var img, vid map[string]interface{}
	if got := alice.upload("photo.png", pngBytes(t), &img); got != http.StatusCreated {
		t.Fatalf("png upload: %d", got)
	}
	if got := alice.upload("clip.mp4", mp4Bytes(), &vid); got != http.StatusCreated {
		t.Fatalf("mp4 upload: %d", got)
	}
	if img["kind"] != "image" || vid["kind"] != "video" || vid["mime_type"] != "video/mp4" {
		t.Errorf("upload replies: %v %v", img, vid)
	}
	imgID, vidID := int(img["media_id"].(float64)), int(vid["media_id"].(float64))

	t.Run("type comes from content, not the name", func(t *testing.T) {
		if got := alice.upload("evil.png", []byte("#!/bin/sh\necho hi"), nil); got != http.StatusUnsupportedMediaType {
			t.Errorf("script named .png: %d", got)
		}
		svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
		if got := alice.upload("x.svg", svg, nil); got != http.StatusUnsupportedMediaType {
			t.Errorf("svg: %d", got)
		}
	})

	t.Run("size limits", func(t *testing.T) {
		big := append(pngBytes(t), make([]byte, 10<<20)...)
		if got := alice.upload("big.png", big, nil); got != http.StatusRequestEntityTooLarge {
			t.Errorf("11 MB image: %d", got)
		}
	})

	t.Run("pending uploads are private", func(t *testing.T) {
		url := img["url"].(string)
		if s, _, _ := alice.fetch(url, nil); s != http.StatusOK {
			t.Errorf("uploader: %d", s)
		}
		if s, _, _ := bob.fetch(url, nil); s != http.StatusNotFound {
			t.Errorf("someone else: %d", s)
		}
		if s, _, _ := anon.fetch(url, nil); s != http.StatusNotFound {
			t.Errorf("logged out: %d", s)
		}
	})

	var post map[string]interface{}
	alice.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
		"category_id": 1, "title": "Sunset at Qixingtan", "body": "", "media_ids": []int{vidID, imgID},
	}, &post)

	t.Run("a photo post needs no text and keeps order", func(t *testing.T) {
		media := post["media"].([]interface{})
		if len(media) != 2 || int(media[0].(map[string]interface{})["media_id"].(float64)) != vidID {
			t.Errorf("media = %v", media)
		}
		alice.expect(http.StatusBadRequest, "POST", "/posts",
			map[string]interface{}{"category_id": 1, "title": "Empty", "body": ""}, nil)
	})

	t.Run("attached media is public, typed, and seekable", func(t *testing.T) {
		s, h, b := anon.fetch(vid["url"].(string), nil)
		if s != http.StatusOK || h.Get("Content-Type") != "video/mp4" || h.Get("X-Content-Type-Options") != "nosniff" ||
			!bytes.Equal(b, mp4Bytes()) {
			t.Errorf("serve: %d %v", s, h)
		}
		s, h, b = anon.fetch(vid["url"].(string), map[string]string{"Range": "bytes=4-7"})
		if s != http.StatusPartialContent || string(b) != "ftyp" || !strings.HasPrefix(h.Get("Content-Range"), "bytes 4-7/") {
			t.Errorf("range: %d %q %v", s, b, h.Get("Content-Range"))
		}
	})

	t.Run("media can be attached once, by its uploader", func(t *testing.T) {
		alice.expect(http.StatusBadRequest, "POST", "/posts", map[string]interface{}{
			"category_id": 1, "title": "Again", "body": "x", "media_ids": []int{imgID},
		}, nil)
		var bobs map[string]interface{}
		bob.upload("b.png", pngBytes(t), &bobs)
		bobID := int(bobs["media_id"].(float64))
		alice.expect(http.StatusBadRequest, "POST", "/posts", map[string]interface{}{
			"category_id": 1, "title": "Stolen", "body": "x", "media_ids": []int{bobID},
		}, nil)
		bob.expect(http.StatusBadRequest, "POST", "/posts", map[string]interface{}{
			"category_id": 1, "title": "Twice", "body": "x", "media_ids": []int{bobID, bobID},
		}, nil)
		// The failed posts rolled back: Bob's upload is still pending and usable
		bob.expect(http.StatusCreated, "POST", "/posts", map[string]interface{}{
			"category_id": 1, "title": "Mine", "body": "x", "media_ids": []int{bobID},
		}, nil)
	})

	t.Run("comments take media too", func(t *testing.T) {
		var up, comment map[string]interface{}
		bob.upload("reply.png", pngBytes(t), &up)
		bob.expect(http.StatusCreated, "POST", fmt.Sprintf("/posts/%d/comments", int(post["post_id"].(float64))),
			map[string]interface{}{"body": "", "media_ids": []int{int(up["media_id"].(float64))}}, &comment)
		if m := comment["media"].([]interface{}); len(m) != 1 {
			t.Errorf("comment media = %v", m)
		}
		var full struct {
			Comments []map[string]interface{} `json:"comments"`
		}
		anon.expect(http.StatusOK, "GET", fmt.Sprintf("/posts/%d", int(post["post_id"].(float64))), nil, &full)
		if len(full.Comments) != 1 || len(full.Comments[0]["media"].([]interface{})) != 1 {
			t.Errorf("comment media in post = %v", full.Comments)
		}
	})

	t.Run("deleting the post hides its media", func(t *testing.T) {
		alice.expect(http.StatusOK, "DELETE", fmt.Sprintf("/posts/%d", int(post["post_id"].(float64))), nil, nil)
		if s, _, _ := anon.fetch(img["url"].(string), nil); s != http.StatusNotFound {
			t.Errorf("media of a deleted post: %d", s)
		}
	})

	t.Run("pending uploads can be removed and are capped", func(t *testing.T) {
		carol, _ := registered(t)
		var first map[string]interface{}
		carol.upload("1.png", pngBytes(t), &first)
		for i := 1; i < 20; i++ {
			if got := carol.upload("n.png", pngBytes(t), nil); got != http.StatusCreated {
				t.Fatalf("upload %d: %d", i, got)
			}
		}
		if got := carol.upload("21.png", pngBytes(t), nil); got != http.StatusTooManyRequests {
			t.Errorf("21st pending upload: %d", got)
		}
		id := int(first["media_id"].(float64))
		bob.expect(http.StatusNotFound, "DELETE", fmt.Sprintf("/uploads/%d", id), nil, nil)
		carol.expect(http.StatusOK, "DELETE", fmt.Sprintf("/uploads/%d", id), nil, nil)
		if s, _, _ := carol.fetch(first["url"].(string), nil); s != http.StatusNotFound {
			t.Errorf("removed upload still served: %d", s)
		}
		if got := carol.upload("again.png", pngBytes(t), nil); got != http.StatusCreated {
			t.Errorf("after removing one: %d", got)
		}
		alice.expect(http.StatusNotFound, "DELETE", fmt.Sprintf("/uploads/%d", vidID), nil, nil) // attached
	})
}

func decodeInto(t *testing.T, r io.Reader, out interface{}) {
	t.Helper()
	raw, _ := io.ReadAll(r)
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("decoding %q: %v", raw, err)
		}
	}
}
