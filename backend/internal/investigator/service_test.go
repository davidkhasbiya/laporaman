package investigator

import (
	"context"
	"errors"
	"testing"
	"time"

	"laporaman/backend/internal/reports"
	"laporaman/backend/internal/virustotal"
)

type dashboardRepository struct {
	called          bool
	updateCalled    bool
	data            DashboardData
	report          ReportDetail
	update          ReviewUpdate
	err             error
	filter          ReportListFilter
	candidateFilter CandidateListFilter
	candidate       WebsiteCandidateDetail
	domain          string
	investigator    string
	expectedStatus  string
	reviewRequest   UpdateReviewRequest
}

func (repository *dashboardRepository) ListWebsiteCandidates(
	_ context.Context,
	filter CandidateListFilter,
) (CandidatePage, error) {
	repository.called = true
	repository.candidateFilter = filter
	return CandidatePage{
		Items: []WebsiteCandidate{{
			Domain: "example.com", ReportCount: 2, VerifiedReportCount: 1,
			UnverifiedReportCount: 1, LatestReportAt: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC),
			Categories:   []CandidateCategoryCount{{Category: "phishing", Count: 2}},
			StatusCounts: []CandidateStatusCount{{Status: "pending_review", Count: 1}, {Status: "internally_verified", Count: 1}},
		}},
		Pagination: ReportListPagination{Page: filter.Page, Limit: filter.Limit, Total: 1, TotalPages: 1},
	}, repository.err
}

func (repository *dashboardRepository) FindWebsiteCandidate(
	_ context.Context,
	domain string,
) (WebsiteCandidateDetail, error) {
	repository.called = true
	repository.domain = domain
	if repository.err != nil {
		return WebsiteCandidateDetail{}, repository.err
	}
	return repository.candidate, nil
}

func (repository *dashboardRepository) LoadDashboard(context.Context) (DashboardData, error) {
	repository.called = true
	return repository.data, repository.err
}

func TestListCandidatesRequiresInvestigatorAndValidatesFilters(t *testing.T) {
	tests := []struct {
		name     string
		token    string
		identity reports.Identity
		filter   CandidateListFilter
		wantErr  error
	}{
		{name: "missing token", wantErr: ErrUnauthorized},
		{
			name: "community role", token: "community-token",
			identity: reports.Identity{Role: "masyarakat"}, wantErr: ErrForbidden,
		},
		{
			name: "unsafe query", token: "investigator-token",
			identity: reports.Identity{Role: "investigator"},
			filter:   CandidateListFilter{Query: "example.com),status.eq.completed"},
			wantErr:  ErrInvalidQuery,
		},
		{
			name: "invalid status", token: "investigator-token",
			identity: reports.Identity{Role: "investigator"},
			filter:   CandidateListFilter{Status: "unsafe"},
			wantErr:  ErrInvalidQuery,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &dashboardRepository{}
			verifier := &identityVerifier{identity: test.identity}
			_, err := NewService(repository, verifier).ListCandidates(
				context.Background(), test.token, test.filter,
			)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if repository.called {
				t.Fatal("candidate repository was called before valid authorization and filters")
			}
		})
	}

	repository := &dashboardRepository{}
	verifier := &identityVerifier{identity: reports.Identity{Role: "investigator"}}
	page, err := NewService(repository, verifier).ListCandidates(
		context.Background(),
		"investigator-token",
		CandidateListFilter{Query: " example.com ", Status: "pending_review", Page: 2, Limit: 500},
	)
	if err != nil {
		t.Fatalf("ListCandidates returned an error: %v", err)
	}
	if !repository.called || repository.candidateFilter.Query != "example.com" ||
		repository.candidateFilter.Status != "pending_review" ||
		repository.candidateFilter.Page != 2 ||
		repository.candidateFilter.Limit != MaxReportListLimit ||
		page.Pagination.Limit != MaxReportListLimit {
		t.Fatalf("unexpected candidate filters or pagination: %#v", repository)
	}
}

func TestCandidateRequiresInvestigatorAndNormalizesExactDomain(t *testing.T) {
	verifier := &identityVerifier{identity: reports.Identity{Role: "investigator"}}
	repository := &dashboardRepository{
		candidate: WebsiteCandidateDetail{
			WebsiteCandidate: WebsiteCandidate{Domain: "example.com"},
			Reports:          []ReportSummary{},
			ReviewHistory:    []CandidateReviewEvent{},
		},
	}
	detail, err := NewService(repository, verifier).Candidate(
		context.Background(), "investigator-token", "Example.COM.",
	)
	if err != nil {
		t.Fatalf("Candidate returned an error: %v", err)
	}
	if repository.domain != "example.com" || detail.Domain != "example.com" {
		t.Fatalf("candidate domain was not normalized exactly: repository=%q detail=%q", repository.domain, detail.Domain)
	}

	repository = &dashboardRepository{}
	verifier = &identityVerifier{identity: reports.Identity{Role: "masyarakat"}}
	_, err = NewService(repository, verifier).Candidate(
		context.Background(), "community-token", "example.com",
	)
	if !errors.Is(err, ErrForbidden) || repository.called {
		t.Fatalf("community candidate lookup error = %v, repository called=%t", err, repository.called)
	}

	verifier = &identityVerifier{identity: reports.Identity{Role: "investigator"}}
	_, err = NewService(repository, verifier).Candidate(
		context.Background(), "investigator-token", "example.com/path",
	)
	if !errors.Is(err, ErrInvalidCandidateDomain) || repository.called {
		t.Fatalf("invalid candidate domain error = %v, repository called=%t", err, repository.called)
	}
}

func (repository *dashboardRepository) FindInvestigatorReport(_ context.Context, reportID string) (ReportDetail, error) {
	repository.called = true
	if repository.err != nil {
		return ReportDetail{}, repository.err
	}
	if repository.report.ID != "" {
		return repository.report, nil
	}
	return ReportDetail{ID: reportID, Status: "pending_review"}, nil
}

func (repository *dashboardRepository) ListInvestigatorReports(
	_ context.Context,
	filter ReportListFilter,
) (ReportListData, error) {
	repository.called = true
	repository.filter = filter
	return ReportListData{
		Items: []ReportSummary{{ID: "report-id", Status: "pending_review"}},
		Pagination: ReportListPagination{
			Page: filter.Page, Limit: filter.Limit, Total: 121, TotalPages: 2,
		},
	}, repository.err
}

func (repository *dashboardRepository) UpdateInvestigatorReportReview(
	_ context.Context,
	reportID string,
	investigatorID string,
	expectedStatus string,
	request UpdateReviewRequest,
) (ReviewUpdate, error) {
	repository.updateCalled = true
	repository.investigator = investigatorID
	repository.expectedStatus = expectedStatus
	repository.reviewRequest = request
	if repository.err != nil {
		return ReviewUpdate{}, repository.err
	}
	return repository.update, nil
}

type identityVerifier struct {
	identity reports.Identity
	err      error
	token    string
}

func (verifier *identityVerifier) VerifyAccessToken(_ context.Context, token string) (reports.Identity, error) {
	verifier.token = token
	return verifier.identity, verifier.err
}

func TestDashboardRequiresVerifiedInvestigatorRole(t *testing.T) {
	repository := &dashboardRepository{data: DashboardData{Stats: DashboardStats{TotalReports: 5}}}
	verifier := &identityVerifier{identity: reports.Identity{UserID: "investigator-id", Role: "investigator"}}
	data, err := NewService(repository, verifier).Dashboard(context.Background(), "valid-token")
	if err != nil {
		t.Fatalf("Dashboard returned an error: %v", err)
	}
	if !repository.called || verifier.token != "valid-token" || data.Stats.TotalReports != 5 {
		t.Fatalf("dashboard did not use verified identity and repository: data=%#v repository=%#v", data, repository)
	}
}

func TestDashboardRejectsMissingInvalidAndNonInvestigatorSessions(t *testing.T) {
	tests := []struct {
		name     string
		token    string
		identity reports.Identity
		err      error
		wantErr  error
	}{
		{name: "missing token", wantErr: ErrUnauthorized},
		{name: "invalid token", token: "expired", err: reports.ErrUnauthorized, wantErr: ErrUnauthorized},
		{name: "community role", token: "valid", identity: reports.Identity{Role: "masyarakat"}, wantErr: ErrForbidden},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &dashboardRepository{}
			verifier := &identityVerifier{identity: test.identity, err: test.err}
			_, err := NewService(repository, verifier).Dashboard(context.Background(), test.token)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if repository.called {
				t.Fatal("repository was called before investigator authorization")
			}
		})
	}
}

func TestDashboardDoesNotReturnSuccessWhenRepositoryFails(t *testing.T) {
	repository := &dashboardRepository{err: errors.New("private database error")}
	verifier := &identityVerifier{identity: reports.Identity{Role: "investigator"}}
	if _, err := NewService(repository, verifier).Dashboard(context.Background(), "valid"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
}

func TestReportRequiresInvestigatorRoleBeforeRepositoryLookup(t *testing.T) {
	repository := &dashboardRepository{}
	verifier := &identityVerifier{identity: reports.Identity{UserID: "user-id", Role: "masyarakat"}}
	_, err := NewService(repository, verifier).Report(
		context.Background(),
		"community-token",
		"a47ac10b-58cc-4372-a567-0e02b2c3d479",
	)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want ErrForbidden", err)
	}
	if repository.called {
		t.Fatal("report repository was called for non-investigator")
	}
}

func TestReportValidatesUUIDAndMapsRepositoryErrors(t *testing.T) {
	verifier := &identityVerifier{identity: reports.Identity{UserID: "investigator-id", Role: "investigator"}}
	repository := &dashboardRepository{}
	_, err := NewService(repository, verifier).Report(context.Background(), "token", "bad-id")
	if !errors.Is(err, ErrInvalidReportID) {
		t.Fatalf("invalid ID error = %v, want ErrInvalidReportID", err)
	}
	if repository.called {
		t.Fatal("repository was called with an invalid report ID")
	}

	repository = &dashboardRepository{err: ErrNotFound}
	_, err = NewService(repository, verifier).Report(
		context.Background(),
		"token",
		"a47ac10b-58cc-4372-a567-0e02b2c3d479",
	)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing report error = %v, want ErrNotFound", err)
	}

	repository = &dashboardRepository{err: errors.New("database unavailable")}
	_, err = NewService(repository, verifier).Report(
		context.Background(),
		"token",
		"a47ac10b-58cc-4372-a567-0e02b2c3d479",
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("repository failure = %v, want ErrUnavailable", err)
	}
}

func TestListReportsRequiresInvestigatorAndClampsLimit(t *testing.T) {
	repository := &dashboardRepository{}
	verifier := &identityVerifier{identity: reports.Identity{UserID: "investigator-id", Role: "investigator"}}
	result, err := NewService(repository, verifier).ListReports(
		context.Background(),
		"valid-token",
		ReportListFilter{
			Query:    " example.com ",
			Status:   "under_review",
			Category: "phishing",
			Page:     2,
			Limit:    500,
		},
	)
	if err != nil {
		t.Fatalf("ListReports returned an error: %v", err)
	}
	if !repository.called || verifier.token != "valid-token" {
		t.Fatal("list request did not verify and use the investigator session")
	}
	if repository.filter.Query != "example.com" || repository.filter.Status != "under_review" ||
		repository.filter.Category != "phishing" || repository.filter.Page != 2 ||
		repository.filter.Limit != MaxReportListLimit {
		t.Fatalf("unexpected normalized filter: %#v", repository.filter)
	}
	if result.Pagination.Limit != MaxReportListLimit || result.Pagination.Total != 121 {
		t.Fatalf("unexpected pagination response: %#v", result.Pagination)
	}
}

func TestListReportsRejectsMissingTokenCommunityRoleAndInvalidFilters(t *testing.T) {
	tests := []struct {
		name     string
		token    string
		identity reports.Identity
		filter   ReportListFilter
		wantErr  error
	}{
		{name: "missing token", wantErr: ErrUnauthorized},
		{
			name:     "community role",
			token:    "community-token",
			identity: reports.Identity{Role: "masyarakat"},
			wantErr:  ErrForbidden,
		},
		{
			name:     "invalid status",
			token:    "investigator-token",
			identity: reports.Identity{Role: "investigator"},
			filter:   ReportListFilter{Status: "pending_review,completed"},
			wantErr:  ErrInvalidQuery,
		},
		{
			name:     "invalid category",
			token:    "investigator-token",
			identity: reports.Identity{Role: "investigator"},
			filter:   ReportListFilter{Category: "not-a-category"},
			wantErr:  ErrInvalidQuery,
		},
		{
			name:     "unsafe search",
			token:    "investigator-token",
			identity: reports.Identity{Role: "investigator"},
			filter:   ReportListFilter{Query: "example.com),status.eq.completed"},
			wantErr:  ErrInvalidQuery,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &dashboardRepository{}
			verifier := &identityVerifier{identity: test.identity}
			_, err := NewService(repository, verifier).ListReports(
				context.Background(), test.token, test.filter,
			)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if repository.called {
				t.Fatal("repository was called before valid authorization and filters")
			}
		})
	}
}

func TestUpdateReportReviewPersistsVerifiedInvestigatorAndValidatedTransition(t *testing.T) {
	repository := &dashboardRepository{
		report: ReportDetail{
			ID:                     "a47ac10b-58cc-4372-a567-0e02b2c3d479",
			Status:                 "pending_review",
			ReviewHistoryAvailable: true,
		},
		update: ReviewUpdate{Status: "under_review"},
	}
	verifier := &identityVerifier{identity: reports.Identity{UserID: "verified-investigator", Role: "investigator"}}
	request := UpdateReviewRequest{Status: "under_review", Notes: "Mulai meninjau laporan ini."}
	_, err := NewService(repository, verifier).UpdateReportReview(
		context.Background(),
		"valid-token",
		repository.report.ID,
		request,
	)
	if err != nil {
		t.Fatalf("UpdateReportReview returned an error: %v", err)
	}
	if !repository.updateCalled || repository.investigator != "verified-investigator" ||
		repository.expectedStatus != "pending_review" || repository.reviewRequest != request {
		t.Fatalf("update did not use verified identity and expected current state: %#v", repository)
	}
}

func TestUpdateReportReviewRequiresHistoryStorage(t *testing.T) {
	repository := &dashboardRepository{
		report: ReportDetail{ID: "a47ac10b-58cc-4372-a567-0e02b2c3d479", Status: "pending_review"},
	}
	verifier := &identityVerifier{identity: reports.Identity{UserID: "investigator-id", Role: "investigator"}}
	_, err := NewService(repository, verifier).UpdateReportReview(
		context.Background(),
		"investigator-token",
		repository.report.ID,
		UpdateReviewRequest{Status: "under_review", Notes: "Mulai meninjau laporan ini."},
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable while review history is unavailable", err)
	}
	if repository.updateCalled {
		t.Fatal("review update was attempted without audit history storage")
	}
}

func TestUpdateReportReviewRejectsUnauthorizedInvalidIDAndInvalidTransitions(t *testing.T) {
	tests := []struct {
		name     string
		token    string
		identity reports.Identity
		reportID string
		request  UpdateReviewRequest
		wantErr  error
	}{
		{name: "missing token", wantErr: ErrUnauthorized},
		{
			name: "community role", token: "community-token",
			identity: reports.Identity{UserID: "community-id", Role: "masyarakat"},
			reportID: "a47ac10b-58cc-4372-a567-0e02b2c3d479",
			request:  UpdateReviewRequest{Status: "under_review", Notes: "Mulai meninjau laporan ini."},
			wantErr:  ErrForbidden,
		},
		{
			name: "invalid report id", token: "investigator-token",
			identity: reports.Identity{UserID: "investigator-id", Role: "investigator"},
			reportID: "not-a-uuid",
			request:  UpdateReviewRequest{Status: "under_review", Notes: "Mulai meninjau laporan ini."},
			wantErr:  ErrInvalidReportID,
		},
		{
			name: "invalid target status", token: "investigator-token",
			identity: reports.Identity{UserID: "investigator-id", Role: "investigator"},
			reportID: "a47ac10b-58cc-4372-a567-0e02b2c3d479",
			request:  UpdateReviewRequest{Status: "made_safe", Notes: "Status yang tidak dikenal."},
			wantErr:  ErrInvalidReview,
		},
		{
			name: "invalid transition", token: "investigator-token",
			identity: reports.Identity{UserID: "investigator-id", Role: "investigator"},
			reportID: "a47ac10b-58cc-4372-a567-0e02b2c3d479",
			request:  UpdateReviewRequest{Status: "completed", Notes: "Menutup laporan secara langsung."},
			wantErr:  ErrInvalidReview,
		},
		{
			name: "short notes", token: "investigator-token",
			identity: reports.Identity{UserID: "investigator-id", Role: "investigator"},
			reportID: "a47ac10b-58cc-4372-a567-0e02b2c3d479",
			request:  UpdateReviewRequest{Status: "under_review", Notes: "pendek"},
			wantErr:  ErrInvalidReview,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &dashboardRepository{}
			verifier := &identityVerifier{identity: test.identity}
			repository.report = ReportDetail{
				ID: test.reportID, Status: "pending_review", ReviewHistoryAvailable: true,
			}
			_, err := NewService(repository, verifier).UpdateReportReview(
				context.Background(), test.token, test.reportID, test.request,
			)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if repository.updateCalled {
				t.Fatal("repository performed an update for an invalid request")
			}
		})
	}
}

type fakeVirusTotalProvider struct {
	called bool
	domain string
	report virustotal.DomainReport
	err    error
}

func (f *fakeVirusTotalProvider) GetDomain(_ context.Context, domain string) (virustotal.DomainReport, error) {
	f.called = true
	f.domain = domain
	if f.err != nil {
		return virustotal.DomainReport{}, f.err
	}
	return f.report, nil
}

func TestCheckVirusTotalSuccess(t *testing.T) {
	provider := &fakeVirusTotalProvider{
		report: virustotal.DomainReport{
			Domain:     "example.com",
			Reputation: -5,
			Stats: virustotal.AnalysisStats{
				Malicious:  2,
				Suspicious: 1,
				Harmless:   50,
				Undetected: 10,
			},
			LastAnalysisDate: 1700000000,
		},
	}
	verifier := &identityVerifier{identity: reports.Identity{Role: "investigator"}}
	svc := NewService(&dashboardRepository{}, verifier, WithVirusTotalProvider(provider))

	res, err := svc.CheckVirusTotal(context.Background(), "valid-token", "https://Example.COM/path")
	if err != nil {
		t.Fatalf("CheckVirusTotal returned error: %v", err)
	}
	if !provider.called || provider.domain != "example.com" {
		t.Fatalf("provider called=%v domain=%q, want called=true domain=example.com", provider.called, provider.domain)
	}
	if res.Domain != "example.com" || !res.Found || res.Reputation != -5 || res.Stats.Malicious != 2 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.LastAnalysisDate == nil || res.LastAnalysisDate.Unix() != 1700000000 {
		t.Fatalf("unexpected LastAnalysisDate: %v", res.LastAnalysisDate)
	}
}

func TestCheckVirusTotalInvalidDomain(t *testing.T) {
	provider := &fakeVirusTotalProvider{}
	verifier := &identityVerifier{identity: reports.Identity{Role: "investigator"}}
	svc := NewService(&dashboardRepository{}, verifier, WithVirusTotalProvider(provider))

	for _, raw := range []string{"", "localhost", "127.0.0.1", "not a domain"} {
		_, err := svc.CheckVirusTotal(context.Background(), "valid-token", raw)
		if !errors.Is(err, ErrInvalidCandidateDomain) {
			t.Fatalf("domain %q: error = %v, want ErrInvalidCandidateDomain", raw, err)
		}
		if provider.called {
			t.Fatalf("provider should not be called for invalid domain %q", raw)
		}
	}
}

func TestCheckVirusTotalProviderErrors(t *testing.T) {
	tests := []struct {
		name    string
		vtErr   error
		wantErr error
	}{
		{name: "not found", vtErr: virustotal.ErrNotFound, wantErr: ErrVirusTotalNotFound},
		{name: "rate limited", vtErr: virustotal.ErrRateLimited, wantErr: ErrVirusTotalRateLimited},
		{name: "timeout", vtErr: virustotal.ErrTimeout, wantErr: ErrVirusTotalTimeout},
		{name: "unavailable", vtErr: virustotal.ErrProviderUnavailable, wantErr: ErrVirusTotalUnavailable},
	}

	verifier := &identityVerifier{identity: reports.Identity{Role: "investigator"}}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			provider := &fakeVirusTotalProvider{err: tc.vtErr}
			svc := NewService(&dashboardRepository{}, verifier, WithVirusTotalProvider(provider))
			_, err := svc.CheckVirusTotal(context.Background(), "valid-token", "example.com")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestCheckVirusTotalAuth(t *testing.T) {
	provider := &fakeVirusTotalProvider{}

	t.Run("unauthorized", func(t *testing.T) {
		verifier := &identityVerifier{err: reports.ErrUnauthorized}
		svc := NewService(&dashboardRepository{}, verifier, WithVirusTotalProvider(provider))
		_, err := svc.CheckVirusTotal(context.Background(), "", "example.com")
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("error = %v, want ErrUnauthorized", err)
		}
	})

	t.Run("non-investigator forbidden", func(t *testing.T) {
		verifier := &identityVerifier{identity: reports.Identity{Role: "masyarakat"}}
		svc := NewService(&dashboardRepository{}, verifier, WithVirusTotalProvider(provider))
		_, err := svc.CheckVirusTotal(context.Background(), "user-token", "example.com")
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("error = %v, want ErrForbidden", err)
		}
	})
}
