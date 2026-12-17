package main

import (
	"net/http"
	"strconv"
	"time"

	"tg_bot/internal/ratelimit"
)

type apiRateLimits struct {
	global *ratelimit.Limiter
	read   *ratelimit.Limiter
	create *ratelimit.Limiter
	update *ratelimit.Limiter
	remove *ratelimit.Limiter
	rate   *ratelimit.Limiter
}

func newAPIRateLimits() *apiRateLimits {
	const maxUsers = 10000

	return &apiRateLimits{
		// Общий лимит: 10 запросов в секунду,
		// с допустимым всплеском до 30 запросов.
		global: ratelimit.New(10, 30, 1),

		read:   ratelimit.New(1, 60, maxUsers),
		create: ratelimit.New(10.0/60, 10, maxUsers),
		update: ratelimit.New(10.0/60, 10, maxUsers),
		remove: ratelimit.New(10.0/60, 10, maxUsers),
		rate:   ratelimit.New(5.0/60, 5, maxUsers),
	}
}

func writeRateLimitError(
	w http.ResponseWriter,
	retry time.Duration,
) {
	seconds := int(retry / time.Second)

	if seconds < 1 {
		seconds = 1
	}

	w.Header().Set(
		"Retry-After",
		strconv.Itoa(seconds),
	)

	w.Header().Set("Cache-Control", "no-store")

	http.Error(
		w,
		"Слишком много запросов. Попробуйте позже.",
		http.StatusTooManyRequests,
	)
}

// globalMiddleware ограничивает запросы
// до проверки Telegram-авторизации.
func (l *apiRateLimits) globalMiddleware(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		ok, retry := l.global.Allow(0)

		if !ok {
			writeRateLimitError(w, retry)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// userMiddleware вызывается после Telegram-авторизации.
func (l *apiRateLimits) userMiddleware(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		userID := miniAppUser(r).ID

		if userID <= 0 {
			http.Error(
				w,
				"Unauthorized",
				http.StatusUnauthorized,
			)
			return
		}

		var limiter *ratelimit.Limiter

		switch {
		case r.URL.Path == "/api/miniapp/settings/rate" &&
			r.Method == http.MethodPut:
			limiter = l.rate

		case r.Method == http.MethodPost:
			limiter = l.create

		case r.Method == http.MethodPut:
			limiter = l.update

		case r.Method == http.MethodDelete:
			limiter = l.remove

		default:
			limiter = l.read
		}

		ok, retry := limiter.Allow(userID)

		if !ok {
			writeRateLimitError(w, retry)
			return
		}

		next.ServeHTTP(w, r)
	})
}
