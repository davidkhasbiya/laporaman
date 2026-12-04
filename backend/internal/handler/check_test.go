package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"laporaman/backend/internal/websitecheck"
)

type checkRepository struct {
	calls  int
	domain string
}

func (repository *checkRepository) CheckDomain(_ context.Context, domain string) (websitecheck.InternalReportSummary, error) {
	repository.calls++
	repository.domain = domain
	return websitecheck.InternalReportSummary{}, nil
}

func TestCheckHandlerRejectsInvalidURLBeforeQueryingRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &checkRepository{}
	router := gin.New()
	router.POST("/api/v1/check", NewCheckHandler(websitecheck.NewService(repository)).Check)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/check", strings.NewReader(`{"url":"http://127.0.0.1"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if repository.calls != 0 {
		t.Fatalf("repository was called %d times for invalid URL", repository.calls)
	}
	if !strings.Contains(response.Body.String(), `"code":"INVALID_URL"`) {
		t.Fatalf("response does not contain INVALID_URL: %s", response.Body.String())
	}
}

func TestCheckHandlerReturnsInternalCheckResult(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &checkRepository{}
	router := gin.New()
	router.POST("/api/v1/check", NewCheckHandler(websitecheck.NewService(repository)).Check)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/check", strings.NewReader(`{"url":"https://Example.COM./path"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if repository.calls != 1 {
		t.Fatalf("repository calls = %d, want 1", repository.calls)
	}
	if repository.domain != "example.com" {
		t.Fatalf("repository domain = %q, want example.com", repository.domain)
	}
	if !strings.Contains(response.Body.String(), `"domain":"example.com"`) ||
		!strings.Contains(response.Body.String(), `"status":"no_indicator"`) {
		t.Fatalf("response lacks normalized result: %s", response.Body.String())
	}
}

func TestCheckHandlerRejectsUnknownRequestFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/v1/check", NewCheckHandler(websitecheck.NewService(&checkRepository{})).Check)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/check",
		strings.NewReader(`{"url":"https://example.com","role":"investigator"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}
