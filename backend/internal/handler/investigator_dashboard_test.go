package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"laporaman/backend/internal/investigator"
	"laporaman/backend/internal/virustotal"
)

type fakeInvestigatorDashboardService struct {
	data            investigator.DashboardData
	err             error
	token           string
	filter          investigator.ReportListFilter
	candidateFilter investigator.CandidateListFilter
	candidateDomain string
	vtDomain        string
	vtResult        investigator.VirusTotalCheckResult
	reviewRequest   investigator.UpdateReviewRequest
}

func (service *fakeInvestigatorDashboardService) CheckVirusTotal(
	_ context.Context,
	token string,
	domain string,
) (investigator.VirusTotalCheckResult, error) {
	service.token = token
	service.vtDomain = domain
	if service.err != nil {
		return investigator.VirusTotalCheckResult{}, service.err
	}
	return service.vtResult, nil
}

func (service *fakeInvestigatorDashboardService) Dashboard(
	_ context.Context,
	token string,
) (investigator.DashboardData, error) {
	service.token = token
	return service.data, service.err
}

func (service *fakeInvestigatorDashboardService) Report(
	_ context.Context,
	token string,
	reportID string,
) (investigator.ReportDetail, error) {
	service.token = token
	if service.err != nil {
		return investigator.ReportDetail{}, service.err
	}
	return investigator.ReportDetail{
		ID: reportID, Status: "pending_review", AllowedTransitions: []string{"under_review"},
		ReviewHistory: []investigator.ReviewEvent{}, ReviewHistoryAvailable: true,
	}, nil
}

func (service *fakeInvestigatorDashboardService) UpdateReportReview(
	_ context.Context,
	token string,
	reportID string,
	request investigator.UpdateReviewRequest,
) (investigator.ReviewUpdate, error) {
	service.token = token
	service.reviewRequest = request
	if service.err != nil {
		return investigator.ReviewUpdate{}, service.err
	}
	return investigator.ReviewUpdate{
		ID: "review-id", ReportID: reportID, PreviousStatus: "pending_review",
		Status: request.Status, Notes: request.Notes,
	}, nil
}

func (service *fakeInvestigatorDashboardService) ListReports(
	_ context.Context,
	token string,
	filter investigator.ReportListFilter,
) (investigator.ReportListData, error) {
	service.token = token
	service.filter = filter
	if service.err != nil {
		return investigator.ReportListData{}, service.err
	}
	return investigator.ReportListData{
		Items: []investigator.ReportSummary{{
			ID: "report-id", URL: "https://example.com", Category: "phishing", Status: "pending_review",
		}},
		Pagination: investigator.ReportListPagination{Page: 2, Limit: 20, Total: 21, TotalPages: 2},
	}, nil
}

func (service *fakeInvestigatorDashboardService) ListCandidates(
	_ context.Context,
	token string,
	filter investigator.CandidateListFilter,
) (investigator.CandidatePage, error) {
	service.token = token
	service.candidateFilter = filter
	if service.err != nil {
		return investigator.CandidatePage{}, service.err
	}
	return investigator.CandidatePage{
		Items: []investigator.WebsiteCandidate{{
			Domain: "example.com", ReportCount: 2, VerifiedReportCount: 1,
			UnverifiedReportCount: 1, Categories: []investigator.CandidateCategoryCount{
				{Category: "phishing", Count: 2},
			},
			StatusCounts: []investigator.CandidateStatusCount{
				{Status: "pending_review", Count: 1},
				{Status: "internally_verified", Count: 1},
			},
		}},
		Pagination: investigator.ReportListPagination{Page: 2, Limit: 20, Total: 21, TotalPages: 2},
	}, nil
}

func (service *fakeInvestigatorDashboardService) Candidate(
	_ context.Context,
	token string,
	domain string,
) (investigator.WebsiteCandidateDetail, error) {
	service.token = token
	service.candidateDomain = domain
	if service.err != nil {
		return investigator.WebsiteCandidateDetail{}, service.err
	}
	return investigator.WebsiteCandidateDetail{
		WebsiteCandidate: investigator.WebsiteCandidate{
			Domain: domain, ReportCount: 1, UnverifiedReportCount: 1,
			Categories: []investigator.CandidateCategoryCount{{Category: "phishing", Count: 1}},
			StatusCounts: []investigator.CandidateStatusCount{
				{Status: "pending_review", Count: 1},
			},
		},
		Reports: []investigator.ReportSummary{{
			ID:  "a47ac10b-58cc-4372-a567-0e02b2c3d479",
			URL: "https://example.com", Category: "phishing", Status: "pending_review",
		}},
		ReviewHistory: []investigator.CandidateReviewEvent{},
	}, nil
}

func TestInvestigatorDashboardHandlerRequiresBearerTokenAndReturnsDashboard(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeInvestigatorDashboardService{
		data: investigator.DashboardData{
			Stats: investigator.DashboardStats{TotalReports: 7, PendingReview: 2},
			RecentReports: []investigator.ReportSummary{{
				ID: "report-id", URL: "https://example.com", Category: "phishing", Status: "pending_review",
			}},
		},
	}
	router := gin.New()
	router.GET("/api/v1/investigator/dashboard", NewInvestigatorDashboardHandler(service).Get)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/investigator/dashboard", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/investigator/dashboard", nil)
	request.Header.Set("Authorization", "Bearer trusted-session-token")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if service.token != "trusted-session-token" {
		t.Fatal("handler did not pass the bearer token for trusted verification")
	}
	for _, field := range []string{`"total_reports":7`, `"pending_review":2`, `"recent_reports"`, `"report-id"`} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("dashboard response missing %s", field)
		}
	}
	if strings.Contains(response.Body.String(), "tracking_token_hash") ||
		strings.Contains(response.Body.String(), "user_id") {
		t.Fatal("dashboard response exposed sensitive report fields")
	}
}

func TestInvestigatorDashboardHandlerMapsAuthorizationAndUnavailableErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "forbidden", err: investigator.ErrForbidden, wantStatus: http.StatusForbidden},
		{name: "unavailable", err: errors.New("private database error"), wantStatus: http.StatusServiceUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := gin.New()
			router.GET(
				"/api/v1/investigator/dashboard",
				NewInvestigatorDashboardHandler(&fakeInvestigatorDashboardService{err: test.err}).Get,
			)
			request := httptest.NewRequest(http.MethodGet, "/api/v1/investigator/dashboard", nil)
			request.Header.Set("Authorization", "Bearer token")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, test.wantStatus, response.Body.String())
			}
			if strings.Contains(response.Body.String(), "private database error") {
				t.Fatal("handler exposed private repository error")
			}
		})
	}
}

func TestInvestigatorReportHandlerReturnsDetailsAndMapsNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET(
		"/api/v1/investigator/reports/:id",
		NewInvestigatorDashboardHandler(&fakeInvestigatorDashboardService{}).GetReport,
	)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/investigator/reports/report-id", nil)
	request.Header.Set("Authorization", "Bearer investigator-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK ||
		!strings.Contains(response.Body.String(), `"status":"pending_review"`) ||
		!strings.Contains(response.Body.String(), `"review_history_available":true`) {
		t.Fatalf("unexpected report detail response: status=%d body=%s", response.Code, response.Body.String())
	}
	request = httptest.NewRequest(http.MethodGet, "/api/v1/investigator/reports/report-id", nil)
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "unauthorized", err: investigator.ErrUnauthorized, wantStatus: http.StatusUnauthorized},
		{name: "forbidden", err: investigator.ErrForbidden, wantStatus: http.StatusForbidden},
		{name: "invalid UUID", err: investigator.ErrInvalidReportID, wantStatus: http.StatusBadRequest},
		{name: "not found", err: investigator.ErrNotFound, wantStatus: http.StatusNotFound},
		{name: "database failure", err: investigator.ErrUnavailable, wantStatus: http.StatusInternalServerError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := gin.New()
			router.GET(
				"/api/v1/investigator/reports/:id",
				NewInvestigatorDashboardHandler(&fakeInvestigatorDashboardService{err: test.err}).GetReport,
			)
			request := httptest.NewRequest(http.MethodGet, "/api/v1/investigator/reports/report-id", nil)
			request.Header.Set("Authorization", "Bearer investigator-token")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, test.wantStatus, response.Body.String())
			}
			if response.Code >= http.StatusInternalServerError &&
				strings.Contains(response.Body.String(), "database failure") {
				t.Fatal("handler exposed internal database error")
			}
		})
	}
}

func TestInvestigatorReportListHandlerRequiresTokenAndReturnsFilteredPage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeInvestigatorDashboardService{}
	router := gin.New()
	router.GET("/api/v1/investigator/reports", NewInvestigatorDashboardHandler(service).List)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/investigator/reports?page=2&limit=20", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = httptest.NewRequest(
		http.MethodGet,
		"/api/v1/investigator/reports?q=example.com%2Flogin&status=under_review&category=phishing&page=2&limit=20",
		nil,
	)
	request.Header.Set("Authorization", "Bearer investigator-token")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if service.token != "investigator-token" ||
		service.filter.Query != "example.com/login" ||
		service.filter.Status != "under_review" ||
		service.filter.Category != "phishing" ||
		service.filter.Page != 2 || service.filter.Limit != 20 {
		t.Fatalf("handler did not pass filters and bearer token: %#v", service)
	}
	for _, field := range []string{`"items"`, `"total":21`, `"total_pages":2`} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("response missing %s", field)
		}
	}
	if strings.Contains(response.Body.String(), "tracking_token_hash") ||
		strings.Contains(response.Body.String(), "user_id") {
		t.Fatal("investigator list response exposed sensitive report fields")
	}
}

func TestInvestigatorReportListHandlerMapsInvalidQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET(
		"/api/v1/investigator/reports",
		NewInvestigatorDashboardHandler(&fakeInvestigatorDashboardService{err: investigator.ErrInvalidQuery}).List,
	)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/investigator/reports?status=invalid", nil)
	request.Header.Set("Authorization", "Bearer investigator-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid query status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestInvestigatorCandidateListHandlerRequiresTokenAndPassesFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeInvestigatorDashboardService{}
	router := gin.New()
	router.GET("/api/v1/investigator/candidates", NewInvestigatorDashboardHandler(service).ListCandidates)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/investigator/candidates", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = httptest.NewRequest(
		http.MethodGet,
		"/api/v1/investigator/candidates?q=example.com&status=under_review&category=phishing&page=2&limit=20",
		nil,
	)
	request.Header.Set("Authorization", "Bearer investigator-token")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if service.token != "investigator-token" ||
		service.candidateFilter.Query != "example.com" ||
		service.candidateFilter.Status != "under_review" ||
		service.candidateFilter.Category != "phishing" ||
		service.candidateFilter.Page != 2 ||
		service.candidateFilter.Limit != 20 {
		t.Fatalf("handler did not pass candidate filters: %#v", service)
	}
	for _, field := range []string{`"domain":"example.com"`, `"report_count":2`, `"total_pages":2`} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("candidate response missing %s", field)
		}
	}
	for _, sensitive := range []string{"tracking_token", "tracking_token_hash", "user_id", "email"} {
		if strings.Contains(response.Body.String(), sensitive) {
			t.Fatalf("candidate response exposed sensitive field %q", sensitive)
		}
	}
}

func TestInvestigatorCandidateDetailHandlerMapsAuthorizationAndValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeInvestigatorDashboardService{}
	router := gin.New()
	router.GET(
		"/api/v1/investigator/candidates/:domain",
		NewInvestigatorDashboardHandler(service).GetCandidate,
	)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/investigator/candidates/example.com", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
	request = httptest.NewRequest(http.MethodGet, "/api/v1/investigator/candidates/example.com", nil)
	request.Header.Set("Authorization", "Bearer investigator-token")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK ||
		service.candidateDomain != "example.com" ||
		!strings.Contains(response.Body.String(), `"reports"`) {
		t.Fatalf("unexpected candidate detail response: status=%d body=%s", response.Code, response.Body.String())
	}

	for _, test := range []struct {
		err        error
		wantStatus int
	}{
		{err: investigator.ErrForbidden, wantStatus: http.StatusForbidden},
		{err: investigator.ErrInvalidCandidateDomain, wantStatus: http.StatusBadRequest},
		{err: investigator.ErrNotFound, wantStatus: http.StatusNotFound},
	} {
		router = gin.New()
		router.GET(
			"/api/v1/investigator/candidates/:domain",
			NewInvestigatorDashboardHandler(&fakeInvestigatorDashboardService{err: test.err}).GetCandidate,
		)
		request = httptest.NewRequest(http.MethodGet, "/api/v1/investigator/candidates/example.com", nil)
		request.Header.Set("Authorization", "Bearer investigator-token")
		response = httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != test.wantStatus {
			t.Fatalf("error %v status = %d, want %d", test.err, response.Code, test.wantStatus)
		}
	}
}

func TestInvestigatorReportReviewHandlerRequiresTokenAndUpdatesStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeInvestigatorDashboardService{}
	router := gin.New()
	router.PATCH(
		"/api/v1/investigator/reports/:id/review",
		NewInvestigatorDashboardHandler(service).UpdateReview,
	)

	request := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/investigator/reports/a47ac10b-58cc-4372-a567-0e02b2c3d479/review",
		strings.NewReader(`{"status":"under_review","notes":"Mulai meninjau laporan ini."}`),
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/investigator/reports/a47ac10b-58cc-4372-a567-0e02b2c3d479/review",
		strings.NewReader(`{"status":"under_review","notes":"Mulai meninjau laporan ini."}`),
	)
	request.Header.Set("Authorization", "Bearer investigator-token")
	request.Header.Set("Content-Type", "application/json")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if service.token != "investigator-token" ||
		service.reviewRequest.Status != "under_review" ||
		service.reviewRequest.Notes != "Mulai meninjau laporan ini." {
		t.Fatalf("handler did not pass the update with verified session token: %#v", service)
	}
}

func TestInvestigatorReportReviewHandlerRejectsUnknownRequestFieldsAndMapsConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.PATCH(
		"/api/v1/investigator/reports/:id/review",
		NewInvestigatorDashboardHandler(&fakeInvestigatorDashboardService{}).UpdateReview,
	)
	request := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/investigator/reports/a47ac10b-58cc-4372-a567-0e02b2c3d479/review",
		strings.NewReader(`{"status":"under_review","notes":"Mulai meninjau laporan ini.","user_id":"attacker"}`),
	)
	request.Header.Set("Authorization", "Bearer investigator-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("unknown request field status = %d, want %d", response.Code, http.StatusBadRequest)
	}

	router = gin.New()
	router.PATCH(
		"/api/v1/investigator/reports/:id/review",
		NewInvestigatorDashboardHandler(&fakeInvestigatorDashboardService{err: investigator.ErrConflict}).UpdateReview,
	)
	request = httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/investigator/reports/a47ac10b-58cc-4372-a567-0e02b2c3d479/review",
		strings.NewReader(`{"status":"under_review","notes":"Mulai meninjau laporan ini."}`),
	)
	request.Header.Set("Authorization", "Bearer investigator-token")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("conflict status = %d, want %d", response.Code, http.StatusConflict)
	}
}

func TestCheckVirusTotalHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		svc := &fakeInvestigatorDashboardService{
			vtResult: investigator.VirusTotalCheckResult{
				Domain:     "example.com",
				Found:      true,
				Reputation: 0,
				Stats:      virustotal.AnalysisStats{Harmless: 55},
			},
		}
		router := gin.New()
		router.POST("/api/v1/investigator/virustotal/check", NewInvestigatorDashboardHandler(svc).CheckVirusTotal)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/investigator/virustotal/check", strings.NewReader(`{"domain":"example.com"}`))
		req.Header.Set("Authorization", "Bearer inv-token")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)

		if res.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
		}
		if svc.vtDomain != "example.com" {
			t.Fatalf("vtDomain = %q, want example.com", svc.vtDomain)
		}
	})

	t.Run("unauthorized without token", func(t *testing.T) {
		router := gin.New()
		router.POST("/api/v1/investigator/virustotal/check", NewInvestigatorDashboardHandler(&fakeInvestigatorDashboardService{}).CheckVirusTotal)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/investigator/virustotal/check", strings.NewReader(`{"domain":"example.com"}`))
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)

		if res.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", res.Code, http.StatusUnauthorized)
		}
	})

	errorCases := []struct {
		name     string
		svcErr   error
		wantCode int
	}{
		{name: "forbidden", svcErr: investigator.ErrForbidden, wantCode: http.StatusForbidden},
		{name: "invalid domain", svcErr: investigator.ErrInvalidCandidateDomain, wantCode: http.StatusBadRequest},
		{name: "not found", svcErr: investigator.ErrVirusTotalNotFound, wantCode: http.StatusNotFound},
		{name: "rate limited", svcErr: investigator.ErrVirusTotalRateLimited, wantCode: http.StatusTooManyRequests},
		{name: "timeout", svcErr: investigator.ErrVirusTotalTimeout, wantCode: http.StatusGatewayTimeout},
		{name: "unavailable", svcErr: investigator.ErrVirusTotalUnavailable, wantCode: http.StatusServiceUnavailable},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.POST("/api/v1/investigator/virustotal/check", NewInvestigatorDashboardHandler(&fakeInvestigatorDashboardService{err: tc.svcErr}).CheckVirusTotal)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/investigator/virustotal/check", strings.NewReader(`{"domain":"example.com"}`))
			req.Header.Set("Authorization", "Bearer inv-token")
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)

			if res.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", res.Code, tc.wantCode)
			}
		})
	}
}
