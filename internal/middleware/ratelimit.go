package middleware

import (
	"fmt"
	"net"
	"net/http"

	"github.com/vivek863/go-rate-limiter/internal/config"
	"github.com/vivek863/go-rate-limiter/internal/redis"
)

// RateLimiter is a higher-order function that returns our middleware
func RateLimiter(rc *redis.RedisClient, cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Identify the user by IP address
			// For a production app, you might use an API Key or JWT instead
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}

			// 2. Fetch the tier configuration (e.g., 'free')
			tierName := "free"
			tier, exists := cfg.Limiter.Tiers[tierName]
			if !exists {
				// If tier isn't found, we default to allowing the request
				// or you can set a hard-coded fallback limit
				next.ServeHTTP(w, r)
				return
			}

			// 3. Construct a unique Redis key for this user/IP
			key := fmt.Sprintf("ratelimit:%s", ip)

			// 4. Call the Redis Engine (The Sliding Window Lua Script)
			allowed, err := rc.CheckLimit(r.Context(), key, tier.Limit, tier.WindowSeconds)
			if err != nil {
				// Log the error and allow the request (fail-open)
				// so a Redis failure doesn't crash your whole API
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			// 5. Handle Rejection
			if !allowed {
				// Best practice: Tell the user what their limit is
				w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", tier.Limit))
				http.Error(w, "Too Many Requests - Limit Exceeded", http.StatusTooManyRequests)
				return
			}

			// 6. Success: Proceed to the actual API handler
			next.ServeHTTP(w, r)
		})
	}
}
