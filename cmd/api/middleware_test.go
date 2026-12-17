package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"tg_bot/internal/miniappauth"
	"tg_bot/internal/ratelimit"
)

func testHandler() http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.WriteHeader(http.StatusOK)
	})
}

func testUserRequest(
	method, path string,
	userID int64,
) *http.Request {
	req := httptest.NewRequest(method, path, nil)

	ctx := context.WithValue(
		req.Context(),
		miniAppContextKey{},
		miniappauth.User{ID: userID},
	)

	return req.WithContext(ctx)
}

func TestGlobalRateLimit(t *testing.T) {
	limits := newAPIRateLimits()
	limits.global = ratelimit.New(0.001, 2, 1)

	handler := limits.globalMiddleware(testHandler())

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(
			http.MethodGet,
			"/api/miniapp/me",
			nil,
		)

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		expected := http.StatusOK

		if i >= 2 {
			expected = http.StatusTooManyRequests
		}

		if rec.Code != expected {
			t.Fatalf(
				"request %d: expected %d, got %d",
				i+1, expected, rec.Code,
			)
		}

		if rec.Code == http.StatusTooManyRequests &&
			rec.Header().Get("Retry-After") == "" {
			t.Fatal("Retry-After header missing")
		}
	}
}

func TestUserRateLimitUnauthorized(t *testing.T) {
	limits := newAPIRateLimits()

	handler := limits.userMiddleware(testHandler())

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/miniapp/me",
		nil,
	)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestUserRateLimitIsolation(t *testing.T) {
	limits := newAPIRateLimits()
	limits.read = ratelimit.New(0.001, 1, 100)

	handler := limits.userMiddleware(testHandler())

	cases := []struct {
		userID   int64
		expected int
	}{
		{100, http.StatusOK},
		{100, http.StatusTooManyRequests},
		{200, http.StatusOK},
		{200, http.StatusTooManyRequests},
	}

	for _, tc := range cases {
		req := testUserRequest(
			http.MethodGet,
			"/api/miniapp/me",
			tc.userID,
		)

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != tc.expected {
			t.Fatalf(
				"user %d: expected %d, got %d",
				tc.userID,
				tc.expected,
				rec.Code,
			)
		}
	}
}

func TestSeparateOperationLimits(t *testing.T) {
	limits := newAPIRateLimits()

	limits.read = ratelimit.New(0.001, 1, 100)
	limits.create = ratelimit.New(0.001, 1, 100)
	limits.update = ratelimit.New(0.001, 1, 100)
	limits.remove = ratelimit.New(0.001, 1, 100)
	limits.rate = ratelimit.New(0.001, 1, 100)

	handler := limits.userMiddleware(testHandler())

	operations := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/miniapp/me"},
		{http.MethodPost, "/api/miniapp/shifts"},
		{http.MethodPut, "/api/miniapp/shifts/1"},
		{http.MethodDelete, "/api/miniapp/shifts/1"},
		{http.MethodPut, "/api/miniapp/settings/rate"},
	}

	for _, op := range operations {
		t.Run(op.method+" "+op.path, func(t *testing.T) {
			for i := 0; i < 2; i++ {
				req := testUserRequest(
					op.method,
					op.path,
					100,
				)

				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)

				expected := http.StatusOK

				if i == 1 {
					expected = http.StatusTooManyRequests
				}

				if rec.Code != expected {
					t.Fatalf(
						"expected %d, got %d",
						expected,
						rec.Code,
					)
				}
			}
		})
	}
}

func TestProtectedRoutesWithoutAuth(t *testing.T) {
	mux := http.NewServeMux()

	err := registerMiniAppRoutes(
		mux,
		"123:test-token",
		miniAppAPI{},
	)

	if err != nil {
		t.Fatal(err)
	}

	routes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/miniapp/me"},
		{http.MethodGet, "/api/miniapp/shifts"},
		{http.MethodPost, "/api/miniapp/shifts"},
		{http.MethodPut, "/api/miniapp/shifts/1"},
		{http.MethodDelete, "/api/miniapp/shifts/1"},
		{http.MethodGet, "/api/miniapp/summary"},
		{http.MethodPut, "/api/miniapp/settings/rate"},
	}

	for _, route := range routes {
		t.Run(
			route.method+" "+route.path,
			func(t *testing.T) {
				req := httptest.NewRequest(
					route.method,
					route.path,
					nil,
				)

				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)

				if rec.Code != http.StatusUnauthorized {
					t.Fatalf(
						"expected 401, got %d",
						rec.Code,
					)
				}
			},
		)
	}
}
