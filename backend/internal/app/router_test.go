package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNewRouterHealthAndCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("FRONTEND_ORIGINS", "https://laporaman.example.com")

	router := NewRouter()

	t.Run("health endpoint", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)

		if res.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
		}
	})

	t.Run("cors preflight allowed origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/investigator/virustotal/check", nil)
		req.Header.Set("Origin", "https://laporaman.example.com")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)

		if res.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", res.Code, http.StatusNoContent)
		}
		if got := res.Header().Get("Access-Control-Allow-Origin"); got != "https://laporaman.example.com" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "https://laporaman.example.com")
		}
	})

	t.Run("investigator route requires auth", func(t *testing.T) {
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/v1/investigator/virustotal/check",
			strings.NewReader(`{"domain":"example.com"}`),
		)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)

		if res.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", res.Code, http.StatusUnauthorized)
		}
	})
}
