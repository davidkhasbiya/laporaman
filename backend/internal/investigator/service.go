package investigator

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"laporaman/backend/internal/reports"
	"laporaman/backend/internal/virustotal"
	"laporaman/backend/internal/websitecheck"
)

var (
	ErrUnauthorized           = errors.New("investigator dashboard requires authentication")
	ErrForbidden              = errors.New("investigator role is required")
	ErrUnavailable            = errors.New("investigator dashboard is unavailable")
	ErrInvalidReportID        = errors.New("investigator report ID is invalid")
	ErrNotFound               = errors.New("investigator report was not found")
	ErrInvalidQuery           = errors.New("investigator report list query is invalid")
	ErrInvalidReview          = errors.New("investigator report review request is invalid")
	ErrConflict               = errors.New("investigator report status has changed")
	ErrInvalidCandidateDomain = errors.New("investigator candidate domain is invalid")
	ErrVirusTotalNotFound     = errors.New("virustotal domain report was not found")
	ErrVirusTotalRateLimited  = errors.New("virustotal rate limit exceeded")
	ErrVirusTotalTimeout      = errors.New("virustotal request timed out")
	ErrVirusTotalUnavailable  = errors.New("virustotal service is unavailable")
)

var reportIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
var reportListSearchPattern = regexp.MustCompile(`^[a-zA-Z0-9._:/?&=+ -]+$`)
var candidateSearchPattern = regexp.MustCompile(`^[a-zA-Z0-9.-]+$`)

const (
	DefaultReportListLimit    = 20
	MaxReportListLimit        = 100
	MaxReportListPage         = 100000
	MaxCandidateReportDetails = 100
)

type DashboardStats struct {
	TotalReports        int `json:"total_reports"`
	PendingReview       int `json:"pending_review"`
	UnderReview         int `json:"under_review"`
	CompletedReview     int `json:"completed_review"`
	NeedMoreInformation int `json:"need_more_information"`
}

type ReportSummary struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Category  string    `json:"category"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ReportDetail struct {
	ID                     string        `json:"id"`
	URL                    string        `json:"url"`
	Category               string        `json:"category"`
	Description            string        `json:"description"`
	Status                 string        `json:"status"`
	CreatedAt              time.Time     `json:"created_at"`
	UpdatedAt              time.Time     `json:"updated_at"`
	AllowedTransitions     []string      `json:"allowed_transitions"`
	ReviewHistory          []ReviewEvent `json:"review_history"`
	ReviewHistoryAvailable bool          `json:"review_history_available"`
}

type ReviewEvent struct {
	ID             string    `json:"id"`
	PreviousStatus string    `json:"previous_status"`
	Status         string    `json:"status"`
	Notes          string    `json:"notes"`
	CreatedAt      time.Time `json:"created_at"`
}

type UpdateReviewRequest struct {
	Status string `json:"status"`
	Notes  string `json:"notes"`
}

type ReviewUpdate struct {
	ID             string    `json:"id"`
	ReportID       string    `json:"report_id"`
	PreviousStatus string    `json:"previous_status"`
	Status         string    `json:"status"`
	Notes          string    `json:"notes"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ReportListFilter struct {
	Query    string
	Status   string
	Category string
	Page     int
	Limit    int
}

type ReportListPagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type ReportListData struct {
	Items      []ReportSummary      `json:"items"`
	Pagination ReportListPagination `json:"pagination"`
}

type CandidateCategoryCount struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

type CandidateStatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type WebsiteCandidate struct {
	Domain                string                   `json:"domain"`
	ReportCount           int                      `json:"report_count"`
	VerifiedReportCount   int                      `json:"verified_report_count"`
	UnverifiedReportCount int                      `json:"unverified_report_count"`
	Categories            []CandidateCategoryCount `json:"categories"`
	StatusCounts          []CandidateStatusCount   `json:"status_counts"`
	LatestReportAt        time.Time                `json:"latest_report_at"`
}

type CandidateListFilter struct {
	Query    string
	Status   string
	Category string
	Page     int
	Limit    int
}

type CandidatePage struct {
	Items      []WebsiteCandidate   `json:"items"`
	Pagination ReportListPagination `json:"pagination"`
}

type CandidateReviewEvent struct {
	ID             string    `json:"id"`
	ReportID       string    `json:"report_id"`
	PreviousStatus string    `json:"previous_status"`
	Status         string    `json:"status"`
	Notes          string    `json:"notes"`
	CreatedAt      time.Time `json:"created_at"`
}

type WebsiteCandidateDetail struct {
	WebsiteCandidate
	Reports                []ReportSummary        `json:"reports"`
	ReportsTruncated       bool                   `json:"reports_truncated"`
	ReviewHistory          []CandidateReviewEvent `json:"review_history"`
	ReviewHistoryAvailable bool                   `json:"review_history_available"`
}

type DashboardData struct {
	Stats         DashboardStats  `json:"stats"`
	RecentReports []ReportSummary `json:"recent_reports"`
	Candidates    []ReportSummary `json:"candidates"`
}

type Repository interface {
	LoadDashboard(context.Context) (DashboardData, error)
	FindInvestigatorReport(context.Context, string) (ReportDetail, error)
	ListInvestigatorReports(context.Context, ReportListFilter) (ReportListData, error)
	UpdateInvestigatorReportReview(context.Context, string, string, string, UpdateReviewRequest) (ReviewUpdate, error)
	ListWebsiteCandidates(context.Context, CandidateListFilter) (CandidatePage, error)
	FindWebsiteCandidate(context.Context, string) (WebsiteCandidateDetail, error)
}

type IdentityProvider interface {
	VerifyAccessToken(context.Context, string) (reports.Identity, error)
}

type VirusTotalProvider interface {
	GetDomain(context.Context, string) (virustotal.DomainReport, error)
}

type VirusTotalCheckResult struct {
	Domain           string                   `json:"domain"`
	Found            bool                     `json:"found"`
	Reputation       int                      `json:"reputation"`
	Stats            virustotal.AnalysisStats `json:"last_analysis_stats"`
	LastAnalysisDate *time.Time               `json:"last_analysis_date,omitempty"`
	Categories       map[string]string        `json:"categories,omitempty"`
	Registrar        string                   `json:"registrar,omitempty"`
	TotalVotes       *virustotal.TotalVotes   `json:"total_votes,omitempty"`
}

type ServiceOption func(*Service)

func WithVirusTotalProvider(provider VirusTotalProvider) ServiceOption {
	return func(service *Service) {
		service.virusTotal = provider
	}
}

type Service struct {
	repository Repository
	identities IdentityProvider
	virusTotal VirusTotalProvider
}

func NewService(repository Repository, identities IdentityProvider, opts ...ServiceOption) *Service {
	service := &Service{repository: repository, identities: identities}
	for _, opt := range opts {
		if opt != nil {
			opt(service)
		}
	}
	return service
}

func (service *Service) Dashboard(ctx context.Context, accessToken string) (DashboardData, error) {
	if _, err := service.investigatorIdentity(ctx, accessToken); err != nil {
		return DashboardData{}, err
	}
	if service.repository == nil {
		return DashboardData{}, ErrUnavailable
	}
	data, err := service.repository.LoadDashboard(ctx)
	if err != nil {
		return DashboardData{}, ErrUnavailable
	}
	return data, nil
}

func (service *Service) Report(ctx context.Context, accessToken, reportID string) (ReportDetail, error) {
	if _, err := service.investigatorIdentity(ctx, accessToken); err != nil {
		return ReportDetail{}, err
	}
	if !reportIDPattern.MatchString(reportID) {
		return ReportDetail{}, ErrInvalidReportID
	}
	if service.repository == nil {
		return ReportDetail{}, ErrUnavailable
	}
	report, err := service.repository.FindInvestigatorReport(ctx, reportID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ReportDetail{}, ErrNotFound
		}
		return ReportDetail{}, ErrUnavailable
	}
	report.AllowedTransitions = allowedTransitions(report.Status)
	return report, nil
}

func (service *Service) UpdateReportReview(
	ctx context.Context,
	accessToken string,
	reportID string,
	request UpdateReviewRequest,
) (ReviewUpdate, error) {
	identity, err := service.investigatorIdentity(ctx, accessToken)
	if err != nil {
		return ReviewUpdate{}, err
	}
	if !reportIDPattern.MatchString(reportID) {
		return ReviewUpdate{}, ErrInvalidReportID
	}
	request.Status = strings.TrimSpace(request.Status)
	request.Notes = strings.TrimSpace(request.Notes)
	if !validReviewStatus(request.Status) ||
		utf8.RuneCountInString(request.Notes) < 10 ||
		utf8.RuneCountInString(request.Notes) > 2000 {
		return ReviewUpdate{}, ErrInvalidReview
	}
	if identity.UserID == "" || service.repository == nil {
		return ReviewUpdate{}, ErrUnavailable
	}

	current, err := service.repository.FindInvestigatorReport(ctx, reportID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ReviewUpdate{}, ErrNotFound
		}
		return ReviewUpdate{}, ErrUnavailable
	}
	if !current.ReviewHistoryAvailable {
		return ReviewUpdate{}, ErrUnavailable
	}
	if !canTransition(current.Status, request.Status) {
		return ReviewUpdate{}, ErrInvalidReview
	}
	result, err := service.repository.UpdateInvestigatorReportReview(
		ctx,
		reportID,
		identity.UserID,
		current.Status,
		request,
	)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			return ReviewUpdate{}, ErrNotFound
		case errors.Is(err, ErrConflict):
			return ReviewUpdate{}, ErrConflict
		case errors.Is(err, ErrInvalidReview):
			return ReviewUpdate{}, ErrInvalidReview
		default:
			return ReviewUpdate{}, ErrUnavailable
		}
	}
	return result, nil
}

func (service *Service) ListReports(
	ctx context.Context,
	accessToken string,
	filter ReportListFilter,
) (ReportListData, error) {
	if _, err := service.investigatorIdentity(ctx, accessToken); err != nil {
		return ReportListData{}, err
	}
	if service.repository == nil {
		return ReportListData{}, ErrUnavailable
	}
	if err := validateReportListFilter(&filter); err != nil {
		return ReportListData{}, err
	}
	data, err := service.repository.ListInvestigatorReports(ctx, filter)
	if err != nil {
		return ReportListData{}, ErrUnavailable
	}
	return data, nil
}

func (service *Service) ListCandidates(
	ctx context.Context,
	accessToken string,
	filter CandidateListFilter,
) (CandidatePage, error) {
	if _, err := service.investigatorIdentity(ctx, accessToken); err != nil {
		return CandidatePage{}, err
	}
	if service.repository == nil {
		return CandidatePage{}, ErrUnavailable
	}
	if err := validateCandidateFilter(&filter); err != nil {
		return CandidatePage{}, err
	}
	data, err := service.repository.ListWebsiteCandidates(ctx, filter)
	if err != nil {
		return CandidatePage{}, ErrUnavailable
	}
	return data, nil
}

func (service *Service) Candidate(
	ctx context.Context,
	accessToken string,
	domain string,
) (WebsiteCandidateDetail, error) {
	if _, err := service.investigatorIdentity(ctx, accessToken); err != nil {
		return WebsiteCandidateDetail{}, err
	}
	normalizedDomain, err := normalizeCandidateDomain(domain)
	if err != nil {
		return WebsiteCandidateDetail{}, err
	}
	if service.repository == nil {
		return WebsiteCandidateDetail{}, ErrUnavailable
	}
	candidate, err := service.repository.FindWebsiteCandidate(ctx, normalizedDomain)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return WebsiteCandidateDetail{}, ErrNotFound
		}
		return WebsiteCandidateDetail{}, ErrUnavailable
	}
	return candidate, nil
}

func validateCandidateFilter(filter *CandidateListFilter) error {
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.Limit == 0 {
		filter.Limit = DefaultReportListLimit
	}
	if filter.Page < 1 || filter.Page > MaxReportListPage || filter.Limit < 1 {
		return ErrInvalidQuery
	}
	if filter.Limit > MaxReportListLimit {
		filter.Limit = MaxReportListLimit
	}
	filter.Query = strings.TrimSpace(filter.Query)
	if len(filter.Query) > 253 ||
		(filter.Query != "" && !candidateSearchPattern.MatchString(filter.Query)) {
		return ErrInvalidQuery
	}
	if filter.Status != "" && !validReportStatus(filter.Status) {
		return ErrInvalidQuery
	}
	if filter.Category != "" && !validReportCategory(filter.Category) {
		return ErrInvalidQuery
	}
	return nil
}

func normalizeCandidateDomain(domain string) (string, error) {
	value := strings.TrimSpace(domain)
	if value == "" || strings.ContainsAny(value, "/?#:@") || strings.ContainsAny(value, " \t\r\n") {
		return "", ErrInvalidCandidateDomain
	}
	target, err := websitecheck.NormalizeTarget("https://" + value)
	if err != nil {
		return "", ErrInvalidCandidateDomain
	}
	return target.Domain, nil
}

func validateReportListFilter(filter *ReportListFilter) error {
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.Limit == 0 {
		filter.Limit = DefaultReportListLimit
	}
	if filter.Page < 1 || filter.Page > MaxReportListPage || filter.Limit < 1 {
		return ErrInvalidQuery
	}
	if filter.Limit > MaxReportListLimit {
		filter.Limit = MaxReportListLimit
	}
	if filter.Status != "" && !validReportStatus(filter.Status) {
		return ErrInvalidQuery
	}
	if filter.Category != "" && !validReportCategory(filter.Category) {
		return ErrInvalidQuery
	}
	filter.Query = strings.TrimSpace(filter.Query)
	if utf8.RuneCountInString(filter.Query) > 300 ||
		(filter.Query != "" && !reportListSearchPattern.MatchString(filter.Query)) {
		return ErrInvalidQuery
	}
	return nil
}

func validReportStatus(status string) bool {
	switch status {
	case "pending_review", "under_review", "internally_verified",
		"need_more_information", "duplicate", "completed":
		return true
	default:
		return false
	}
}

func validReportCategory(category string) bool {
	switch category {
	case "online_gambling", "phishing", "digital_fraud", "other":
		return true
	default:
		return false
	}
}

func allowedTransitions(status string) []string {
	switch status {
	case "pending_review":
		return []string{"under_review"}
	case "under_review":
		return []string{"internally_verified", "need_more_information", "duplicate"}
	case "need_more_information":
		return []string{"under_review"}
	case "internally_verified":
		return []string{"completed"}
	default:
		return []string{}
	}
}

func canTransition(previousStatus, nextStatus string) bool {
	for _, status := range allowedTransitions(previousStatus) {
		if status == nextStatus {
			return true
		}
	}
	return false
}

func validReviewStatus(status string) bool {
	switch status {
	case "under_review", "internally_verified", "need_more_information", "duplicate", "completed":
		return true
	default:
		return false
	}
}

func (service *Service) investigatorIdentity(ctx context.Context, accessToken string) (reports.Identity, error) {
	if strings.TrimSpace(accessToken) == "" || service.identities == nil {
		return reports.Identity{}, ErrUnauthorized
	}
	identity, err := service.identities.VerifyAccessToken(ctx, accessToken)
	if err != nil {
		if errors.Is(err, reports.ErrUnauthorized) {
			return reports.Identity{}, ErrUnauthorized
		}
		return reports.Identity{}, ErrUnavailable
	}
	if identity.Role != "investigator" {
		return reports.Identity{}, ErrForbidden
	}
	return identity, nil
}

func (service *Service) CheckVirusTotal(
	ctx context.Context,
	accessToken string,
	rawDomain string,
) (VirusTotalCheckResult, error) {
	if _, err := service.investigatorIdentity(ctx, accessToken); err != nil {
		return VirusTotalCheckResult{}, err
	}

	domain, err := normalizeVirusTotalDomain(rawDomain)
	if err != nil {
		return VirusTotalCheckResult{}, ErrInvalidCandidateDomain
	}

	if service.virusTotal == nil {
		return VirusTotalCheckResult{}, ErrVirusTotalUnavailable
	}

	report, err := service.virusTotal.GetDomain(ctx, domain)
	if err != nil {
		switch {
		case errors.Is(err, virustotal.ErrNotFound):
			return VirusTotalCheckResult{}, ErrVirusTotalNotFound
		case errors.Is(err, virustotal.ErrRateLimited):
			return VirusTotalCheckResult{}, ErrVirusTotalRateLimited
		case errors.Is(err, virustotal.ErrTimeout):
			return VirusTotalCheckResult{}, ErrVirusTotalTimeout
		case errors.Is(err, virustotal.ErrInvalidRequest):
			return VirusTotalCheckResult{}, ErrInvalidCandidateDomain
		default:
			return VirusTotalCheckResult{}, ErrVirusTotalUnavailable
		}
	}

	var lastAnalysisDate *time.Time
	if report.LastAnalysisDate > 0 {
		t := time.Unix(report.LastAnalysisDate, 0).UTC()
		lastAnalysisDate = &t
	}

	resultDomain := strings.TrimSpace(report.Domain)
	if resultDomain == "" {
		resultDomain = domain
	}

	return VirusTotalCheckResult{
		Domain:           resultDomain,
		Found:            true,
		Reputation:       report.Reputation,
		Stats:            report.Stats,
		LastAnalysisDate: lastAnalysisDate,
		Categories:       report.Categories,
		Registrar:        report.Registrar,
		TotalVotes:       report.TotalVotes,
	}, nil
}

func normalizeVirusTotalDomain(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ErrInvalidCandidateDomain
	}
	candidate := trimmed
	if !strings.Contains(trimmed, "://") {
		candidate = "https://" + trimmed
	}
	target, err := websitecheck.NormalizeTarget(candidate)
	if err != nil {
		return "", err
	}
	return target.Domain, nil
}
