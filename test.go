package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	// Initialize RateLimiter
	rl := &RateLimiter{
		visitors: make(map[string]*Visitor),
	}

	// Wrap the handler
	handler := rl.LimitMiddleware(http.HandlerFunc(helloHandler))

	// Simulate requests from the same IP
	ip := "127.0.0.1:12345"
	for i := 1; i <= 7; i++ {
		req := httptest.NewRequest("GET", "http://localhost:8080/", nil)
		req.RemoteAddr = ip
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		if i <= 5 && rr.Code != http.StatusOK {
			t.Errorf("request %d: expected 200 OK, got %d", i, rr.Code)
		}
		if i > 5 && rr.Code != http.StatusTooManyRequests {
			t.Errorf("request %d: expected 429 Too Many Requests, got %d", i, rr.Code)
		}
	}

	// Test reset after 1 minute
	time.Sleep(61 * time.Second)
	req := httptest.NewRequest("GET", "http://localhost:8080/", nil)
	req.RemoteAddr = ip
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("after window reset: expected 200 OK, got %d", rr.Code)
	}
}

