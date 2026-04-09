package middleware

import (
	"fmt"
	"net/http"
	"time"
	"todo-list-api/util"

	"github.com/redis/go-redis/v9"
)

func (m *Middlewares) RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Rate limit per IP
		ip := r.RemoteAddr
		key := fmt.Sprintf("rate_limit:%s", ip)

		ctx := r.Context()
		val, err := m.rdb.Get(ctx, key).Int()
		if err == redis.Nil {
			// Key does not exist, set it to 1 with 1 minute expiration
			err = m.rdb.Set(ctx, key, 1, time.Minute).Err()
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
		} else if err != nil {
			next.ServeHTTP(w, r)
			return
		} else {
			if val >= 100 { // 100 requests per minute
				util.SendError(w, http.StatusTooManyRequests, "Too many requests. Please try again later.")
				return
			}
			err = m.rdb.Incr(ctx, key).Err()
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
