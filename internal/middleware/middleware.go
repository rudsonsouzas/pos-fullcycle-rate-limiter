package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"

	"rate-limiter/config"
	"rate-limiter/internal/limiter"
)

type RateLimiterMiddleware struct {
	limiter *limiter.RateLimiter
	config  *config.Config
}

func NewMiddleware(l *limiter.RateLimiter, cfg *config.Config) *RateLimiterMiddleware {
	return &RateLimiterMiddleware{
		limiter: l,
		config:  cfg,
	}
}

func (m *RateLimiterMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.Background()

		var key string
		var maxRequests int
		var blockDuration = m.config.IPBlockDuration

		token := r.Header.Get("API_KEY")

		if token != "" {
			key = token
			if tokenCfg, exists := m.config.TokenConfigs[token]; exists {
				maxRequests = tokenCfg.MaxRequests
				blockDuration = tokenCfg.BlockDuration
			} else {
				maxRequests = m.config.DefaultTokenMaxRequests
				blockDuration = m.config.DefaultTokenBlockDuration
			}
		} else {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				key = strings.Split(r.RemoteAddr, ":")[0]
			} else {
				key = ip
			}
			maxRequests = m.config.IPMaxRequests
			blockDuration = m.config.IPBlockDuration
		}

		if !m.limiter.IsAllowed(ctx, key, maxRequests, blockDuration) {
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte("you have reached the maximum number of requests or actions allowed within a certain time frame"))
			return
		}

		next.ServeHTTP(w, r)
	})
}
