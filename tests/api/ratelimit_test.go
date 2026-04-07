package tests

import (
	"ASP/internal/config"
	"ASP/internal/global"
	"ASP/internal/initialize"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRateLimit_OnHealthEndpoint(t *testing.T) {
	global.Config = &config.Config{
		Server: config.ServerConfig{
			Mode: "test",
			Port: 8080,
		},
		RateLimit: config.RateLimitConfig{
			Enable: true,
			Limit:  10,
			Burst:  10,
		},
	}

	engine := initialize.Routers()

	// 1. First 10 requests should pass (Burst size)
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i+1, w.Code)
		}
	}

	// 2. The 11th request should be rate limited
	reqLimit := httptest.NewRequest(http.MethodGet, "/health", nil)
	wLimit := httptest.NewRecorder()
	engine.ServeHTTP(wLimit, reqLimit)
	if wLimit.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 11th request, got %d", wLimit.Code)
	}
}
