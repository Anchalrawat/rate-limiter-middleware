package main

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

type Visitor struct {
	LastAccess time.Time
	Count      int
}

type RateLimiter struct {
	visitors map[string]*Visitor
	mu       sync.Mutex
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "welcome to mercari!!")
}


func (rl *RateLimiter) LimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		rl.mu.Lock()

		visitor, exists := rl.visitors[ip]

		if !exists {
			rl.visitors[ip] = &Visitor{
				Count:      1,
				LastAccess: time.Now(),
			}
			rl.mu.Unlock()
			next.ServeHTTP(w, r)
			return
		}

		if time.Since(visitor.LastAccess) > time.Minute {
			visitor.Count = 0
			visitor.LastAccess = time.Now()
		}

		if visitor.Count >= 5 {
			rl.mu.Unlock() 
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		visitor.Count++

		rl.mu.Unlock()

		next.ServeHTTP(w, r)
	})
}


func (rl *RateLimiter) CleanupVisitors() {
	for {
		time.Sleep(time.Minute)

		rl.mu.Lock()
		for ip, visitor := range rl.visitors {
			if time.Since(visitor.LastAccess) > time.Minute {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}


func main() {
	rl := &RateLimiter{
		visitors: make(map[string]*Visitor),
	}

	go rl.CleanupVisitors()

	mux := http.NewServeMux()
	mux.HandleFunc("/", helloHandler)

	fmt.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", rl.LimitMiddleware(mux)); err != nil {
		fmt.Println(err)
	}
}

