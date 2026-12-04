package handler

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"laporaman/backend/internal/reports"
)

type fakeReportRepository struct {
	record reports.Record
	calls  int
}

func (repository *fakeReportRepository) CreateReport(_ context.Context, record reports.Record) (reports.CreatedReport, error) {
	repository.calls++
	repository.record = record
	return reports.CreatedReport{
		ID:        "report-id",
		URL:       record.URL,
		Category:  record.Category,
		Status:    "pending_review",
		CreatedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
	}, nil
}

func (repository *fakeReportRepository) FindReportByTrackingHash(
	_ context.Context,
	_ string,
) (reports.TrackedReport, error) {
	return reports.TrackedReport{
		ID:        "report-id",
		URL:       "https://example.com",
		Category:  "phishing",
		Status:    "pending_review",
		CreatedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
	}, nil
}

func (repository *fakeReportRepository) ListReports(
	_ context.Context,
	_ string,
	filter reports.ReportListFilter,
) (reports.ReportPage, error) {
	return reports.ReportPage{
		Items: []reports.ReportSummary{{
			ID: "report-id", URL: "https://example.com", Category: "phishing",
			Status: "pending_review", CreatedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
		}},
		Pagination: reports.ReportPagination{Page: filter.Page, Limit: filter.Limit, Total: 1},
	}, nil
}

func (repository *fakeReportRepository) FindOwnedReport(
	_ context.Context,
	_ string,
	reportID string,
) (reports.ReportDetail, error) {
	return reports.ReportDetail{
		ID: reportID, URL: "https://example.com", Category: "phishing",
		Description: "Description for the account-owned report.", Status: "pending_review",
		CreatedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
	}, nil
}

type fakeReportIdentityProvider struct {
	identity reports.Identity
	err      error
}

func (provider fakeReportIdentityProvider) VerifyAccessToken(_ context.Context, _ string) (reports.Identity, error) {
	return provider.identity, provider.err
}

func TestCreateReportHandlerReturnsTrackingTokenForAnonymousSubmission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &fakeReportRepository{}
	router := gin.New()
	router.POST("/api/v1/reports", NewReportHandler(reports.NewService(repository, nil)).Create)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/reports",
		strings.NewReader(`{"url":"https://example.com","category":"phishing","description":"Website ini meminta password melalui halaman yang mencurigakan."}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if repository.calls != 1 || repository.record.UserID != nil {
		t.Fatalf("anonymous user was not stored as NULL: %#v", repository.record.UserID)
	}
	for _, field := range []string{`"tracking_token":`, `"status":"pending_review"`, `"report-id"`} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("response missing %s", field)
		}
	}
	if strings.Contains(response.Body.String(), "tracking_token_hash") ||
		strings.Contains(response.Body.String(), repository.record.TrackingTokenHash) {
		t.Fatal("response exposed the tracking token hash")
	}
}

func TestCreateReportHandlerUsesBearerTokenForCommunityIdentity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &fakeReportRepository{}
	identities := fakeReportIdentityProvider{
		identity: reports.Identity{UserID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", Role: "masyarakat"},
	}
	router := gin.New()
	router.POST("/api/v1/reports", NewReportHandler(reports.NewService(repository, identities)).Create)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/reports",
		strings.NewReader(`{"url":"https://example.com","category":"other","description":"Informasi laporan yang cukup panjang untuk diproses."}`),
	)
	request.Header.Set("Authorization", "Bearer valid-user-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if repository.record.UserID == nil || *repository.record.UserID != identities.identity.UserID {
		t.Fatalf("report user ID was not trusted identity: %#v", repository.record.UserID)
	}
	if strings.Contains(response.Body.String(), "valid-user-token") {
		t.Fatal("response exposed the access token")
	}
}

func TestCreateReportHandlerRejectsInvestigatorAccountAndUserIDBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &fakeReportRepository{}
	identities := fakeReportIdentityProvider{
		identity: reports.Identity{UserID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", Role: "investigator"},
	}
	router := gin.New()
	router.POST("/api/v1/reports", NewReportHandler(reports.NewService(repository, identities)).Create)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/reports",
		strings.NewReader(`{"url":"https://example.com","category":"other","description":"Informasi laporan yang cukup panjang untuk diproses."}`),
	)
	request.Header.Set("Authorization", "Bearer investigator-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("investigator status = %d, want %d", response.Code, http.StatusForbidden)
	}
	if repository.calls != 0 {
		t.Fatal("investigator report was inserted")
	}

	request = httptest.NewRequest(
		http.MethodPost,
		"/api/v1/reports",
		strings.NewReader(`{"url":"https://example.com","category":"other","description":"Informasi laporan yang cukup panjang untuk diproses.","user_id":"attacker-id"}`),
	)
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("request with user_id status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestCreateReportHandlerRejectsInvalidBearerAndValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &fakeReportRepository{}
	identities := fakeReportIdentityProvider{err: reports.ErrUnauthorized}
	router := gin.New()
	router.POST("/api/v1/reports", NewReportHandler(reports.NewService(repository, identities)).Create)

	validBody := `{"url":"https://example.com","category":"other","description":"Informasi laporan yang cukup panjang untuk diproses."}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/reports", strings.NewReader(validBody))
	request.Header.Set("Authorization", "Bearer expired-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = httptest.NewRequest(
		http.MethodPost,
		"/api/v1/reports",
		strings.NewReader(`{"url":"http://localhost","category":"","description":"   "}`),
	)
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid report status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestCreateReportHandlerDoesNotReturnSuccessWhenRepositoryFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST(
		"/api/v1/reports",
		NewReportHandler(reports.NewService(failingReportRepository{}, nil)).Create,
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/reports",
		strings.NewReader(`{"url":"https://example.com","category":"other","description":"Informasi laporan yang cukup panjang untuk diproses."}`),
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestTrackReportHandlerAcceptsTokenInRequestBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST(
		"/api/v1/reports/track",
		NewReportHandler(reports.NewService(&fakeReportRepository{}, nil)).Track,
	)
	randomToken := make([]byte, 32)
	if _, err := rand.Read(randomToken); err != nil {
		t.Fatal(err)
	}
	token := base64.RawURLEncoding.EncodeToString(randomToken)
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/reports/track",
		strings.NewReader(`{"tracking_token":"`+token+`"}`),
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if strings.Contains(response.Body.String(), token) ||
		strings.Contains(response.Body.String(), "tracking_token_hash") {
		t.Fatal("tracking response exposed the token or its hash")
	}
}

func TestTrackReportHandlerDoesNotEchoInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST(
		"/api/v1/reports/track",
		NewReportHandler(reports.NewService(notFoundReportRepository{}, nil)).Track,
	)
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/reports/track",
		strings.NewReader(`{"tracking_token":"wrong-token"}`),
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	if strings.Contains(response.Body.String(), "wrong-token") {
		t.Fatal("tracking error echoed the submitted token")
	}
}

func TestListMineRequiresAuthorizationAndReturnsPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET(
		"/api/v1/reports/me",
		NewReportHandler(reports.NewService(&fakeReportRepository{}, fakeReportIdentityProvider{
			identity: reports.Identity{UserID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", Role: "masyarakat"},
		})).ListMine,
	)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/reports/me?page=2&limit=5&status=under_review&search=Example.com", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("missing authorization status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/reports/me?page=2&limit=5&status=under_review&search=Example.com", nil)
	request.Header.Set("Authorization", "Bearer community-token")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, field := range []string{`"page":2`, `"limit":5`, `"total":1`, `"pending_review"`} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("response missing %s", field)
		}
	}
	if strings.Contains(response.Body.String(), "tracking_token_hash") ||
		strings.Contains(response.Body.String(), "description") {
		t.Fatal("list response exposed fields that should not be included")
	}
}

func TestGetMineReturnsSafeNotFoundForUnownedReport(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET(
		"/api/v1/reports/:id",
		NewReportHandler(reports.NewService(notFoundReportRepository{}, fakeReportIdentityProvider{
			identity: reports.Identity{UserID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", Role: "masyarakat"},
		})).GetMine,
	)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/reports/a47ac10b-58cc-4372-a567-0e02b2c3d479", nil)
	request.Header.Set("Authorization", "Bearer community-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound ||
		!strings.Contains(response.Body.String(), "tidak ditemukan atau tidak dapat diakses") {
		t.Fatalf("unexpected non-owner response: status=%d body=%s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "tracking_token_hash") ||
		strings.Contains(response.Body.String(), "investigator") {
		t.Fatal("not-found response exposed private report data")
	}
}

func TestGetMineReturnsOnlyAccountReportDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET(
		"/api/v1/reports/:id",
		NewReportHandler(reports.NewService(&fakeReportRepository{}, fakeReportIdentityProvider{
			identity: reports.Identity{UserID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", Role: "masyarakat"},
		})).GetMine,
	)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/reports/a47ac10b-58cc-4372-a567-0e02b2c3d479", nil)
	request.Header.Set("Authorization", "Bearer community-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, field := range []string{`"description":"Description for the account-owned report."`, `"status":"pending_review"`} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("detail response missing %s", field)
		}
	}
	for _, privateField := range []string{"tracking_token_hash", "tracking_token", "investigation_notes", "access_token"} {
		if strings.Contains(response.Body.String(), privateField) {
			t.Errorf("detail response exposed %s", privateField)
		}
	}
}

type failingReportRepository struct{}

func (failingReportRepository) CreateReport(context.Context, reports.Record) (reports.CreatedReport, error) {
	return reports.CreatedReport{}, errors.New("private database error")
}

func (failingReportRepository) FindReportByTrackingHash(context.Context, string) (reports.TrackedReport, error) {
	return reports.TrackedReport{}, errors.New("private database error")
}

func (failingReportRepository) ListReports(context.Context, string, reports.ReportListFilter) (reports.ReportPage, error) {
	return reports.ReportPage{}, errors.New("private database error")
}

func (failingReportRepository) FindOwnedReport(context.Context, string, string) (reports.ReportDetail, error) {
	return reports.ReportDetail{}, errors.New("private database error")
}

type notFoundReportRepository struct{}

func (notFoundReportRepository) CreateReport(context.Context, reports.Record) (reports.CreatedReport, error) {
	return reports.CreatedReport{}, errors.New("not used")
}

func (notFoundReportRepository) FindReportByTrackingHash(context.Context, string) (reports.TrackedReport, error) {
	return reports.TrackedReport{}, reports.ErrNotFound
}

func (notFoundReportRepository) ListReports(context.Context, string, reports.ReportListFilter) (reports.ReportPage, error) {
	return reports.ReportPage{}, reports.ErrNotFound
}

func (notFoundReportRepository) FindOwnedReport(context.Context, string, string) (reports.ReportDetail, error) {
	return reports.ReportDetail{}, reports.ErrNotFound
}
