package httpapi

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// RateLimit allows each client IP at most limit requests per window. Counts are
// per process. Behind a proxy every client shares the proxy's IP.
func RateLimit(limit int, window time.Duration) func(http.Handler) http.Handler {
	var mu sync.Mutex
	var reset time.Time
	counts := map[string]int{}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}

			mu.Lock()
			if now := time.Now(); now.After(reset) {
				clear(counts)
				reset = now.Add(window)
			}
			counts[ip]++
			over, wait := counts[ip] > limit, time.Until(reset)
			mu.Unlock()

			if over {
				w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
				http.Error(w, "too many requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
