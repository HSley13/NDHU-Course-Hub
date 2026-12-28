package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRateLimiterBurstThenReject(t *testing.T) {
	rl := NewRateLimiter(0.001, 3) // effectively no refill during the test

	for i := 0; i < 3; i++ {
		if !rl.Allow("1.2.3.4") {
			t.Fatalf("request %d within burst was rejected", i+1)
		}
	}
	if rl.Allow("1.2.3.4") {
		t.Fatal("request beyond burst was allowed")
	}
	if !rl.Allow("5.6.7.8") {
		t.Fatal("a different IP should have its own bucket")
	}
}

// Requests from the same IP on different source ports must share a bucket.
func TestRateLimiterIgnoresSourcePort(t *testing.T) {
	rl := NewRateLimiter(0.001, 1)
	h := rl.Limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	codes := []int{}
	for _, addr := range []string{"10.0.0.1:50001", "10.0.0.1:50002"} {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		codes = append(codes, rec.Code)
	}

	if codes[0] != http.StatusOK || codes[1] != http.StatusTooManyRequests {
		t.Fatalf("got status codes %v, want [200 429]", codes)
	}
}
