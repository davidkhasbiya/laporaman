package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"laporaman/backend/internal/investigator"
	"laporaman/backend/internal/websitecheck"
)

const maxCandidateResponseSize = 1024 * 1024

var candidateReportIDPattern = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`,
)

func (repository *ReportsRepository) ListWebsiteCandidates(
	ctx context.Context,
	filter investigator.CandidateListFilter,
) (investigator.CandidatePage, error) {
	requestBody, err := json.Marshal(struct {
		Query    *string `json:"p_query"`
		Status   *string `json:"p_status"`
		Category *string `json:"p_category"`
		Page     int     `json:"p_page"`
		Limit    int     `json:"p_limit"`
	}{
		Query:    optionalCandidateFilter(filter.Query),
		Status:   optionalCandidateFilter(filter.Status),
		Category: optionalCandidateFilter(filter.Category),
		Page:     filter.Page,
		Limit:    filter.Limit,
	})
	if err != nil {
		return investigator.CandidatePage{}, ErrUnavailable
	}

	body, err := repository.callInvestigatorRPC(ctx, "list_investigator_candidates", requestBody)
	if err != nil {
		return investigator.CandidatePage{}, err
	}
	var result investigator.CandidatePage
	if err := json.Unmarshal(body, &result); err != nil || result.Items == nil ||
		result.Pagination.Page != filter.Page ||
		result.Pagination.Limit != filter.Limit ||
		result.Pagination.Total < 0 ||
		result.Pagination.TotalPages < 0 ||
		len(result.Items) > filter.Limit {
		log.Printf("supabase investigator candidates response is invalid")
		return investigator.CandidatePage{}, ErrUnavailable
	}
	expectedPages := 0
	if result.Pagination.Total > 0 {
		expectedPages = (result.Pagination.Total-1)/filter.Limit + 1
	}
	if result.Pagination.TotalPages != expectedPages {
		log.Printf("supabase investigator candidates pagination is inconsistent")
		return investigator.CandidatePage{}, ErrUnavailable
	}

	seenDomains := make(map[string]struct{}, len(result.Items))
	for _, candidate := range result.Items {
		if !validWebsiteCandidate(candidate) {
			log.Printf("supabase investigator candidates contains an invalid candidate row")
			return investigator.CandidatePage{}, ErrUnavailable
		}
		if _, exists := seenDomains[candidate.Domain]; exists {
			log.Printf("supabase investigator candidates contains duplicate domains")
			return investigator.CandidatePage{}, ErrUnavailable
		}
		seenDomains[candidate.Domain] = struct{}{}
	}
	return result, nil
}

func (repository *ReportsRepository) FindWebsiteCandidate(
	ctx context.Context,
	domain string,
) (investigator.WebsiteCandidateDetail, error) {
	requestBody, err := json.Marshal(struct {
		Domain string `json:"p_domain"`
	}{Domain: domain})
	if err != nil {
		return investigator.WebsiteCandidateDetail{}, ErrUnavailable
	}
	body, err := repository.callInvestigatorRPC(ctx, "get_investigator_candidate", requestBody)
	if err != nil {
		return investigator.WebsiteCandidateDetail{}, err
	}

	var result investigator.WebsiteCandidateDetail
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("supabase investigator candidate detail response is invalid")
		return investigator.WebsiteCandidateDetail{}, ErrUnavailable
	}
	if result.Domain == "" {
		return investigator.WebsiteCandidateDetail{}, investigator.ErrNotFound
	}
	if result.Domain != domain || !validWebsiteCandidate(result.WebsiteCandidate) ||
		result.Reports == nil || len(result.Reports) > investigator.MaxCandidateReportDetails ||
		len(result.Reports) > result.ReportCount ||
		result.ReportsTruncated != (result.ReportCount > len(result.Reports)) {
		log.Printf("supabase investigator candidate detail contains invalid summary data")
		return investigator.WebsiteCandidateDetail{}, ErrUnavailable
	}

	reportIDs := make([]string, 0, len(result.Reports))
	reportIDSet := make(map[string]struct{}, len(result.Reports))
	for _, report := range result.Reports {
		if !validCandidateReport(report, domain) {
			log.Printf("supabase investigator candidate detail contains an invalid report row")
			return investigator.WebsiteCandidateDetail{}, ErrUnavailable
		}
		if _, exists := reportIDSet[report.ID]; exists {
			log.Printf("supabase investigator candidate detail contains duplicate reports")
			return investigator.WebsiteCandidateDetail{}, ErrUnavailable
		}
		reportIDs = append(reportIDs, report.ID)
		reportIDSet[report.ID] = struct{}{}
	}
	if len(reportIDs) == 0 {
		return investigator.WebsiteCandidateDetail{}, ErrUnavailable
	}

	history, historyAvailable, err := repository.findCandidateReviewHistory(ctx, reportIDs, reportIDSet)
	if err != nil {
		return investigator.WebsiteCandidateDetail{}, err
	}
	result.ReviewHistory = history
	result.ReviewHistoryAvailable = historyAvailable
	return result, nil
}

func (repository *ReportsRepository) callInvestigatorRPC(
	ctx context.Context,
	functionName string,
	requestBody []byte,
) ([]byte, error) {
	if repository.baseURL == "" || repository.apiKey == "" {
		return nil, ErrUnavailable
	}
	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/rpc/" + functionName)
	if err != nil {
		log.Printf("supabase investigator candidate RPC has an invalid endpoint")
		return nil, ErrUnavailable
	}
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint.String(),
		bytes.NewReader(requestBody),
	)
	if err != nil {
		log.Printf("supabase investigator candidate RPC request could not be created: %v", err)
		return nil, ErrUnavailable
	}
	repository.setServiceHeaders(request)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := repository.client.Do(request)
	if err != nil {
		log.Printf("supabase investigator candidate RPC request failed: %v", err)
		return nil, ErrUnavailable
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxCandidateResponseSize+1))
	if err != nil || len(body) > maxCandidateResponseSize {
		log.Printf("supabase investigator candidate RPC response could not be read or exceeded its size limit")
		return nil, ErrUnavailable
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		logSupabaseResponseFailure("investigator candidate RPC", response.StatusCode, body)
		return nil, ErrUnavailable
	}
	return body, nil
}

func (repository *ReportsRepository) findCandidateReviewHistory(
	ctx context.Context,
	reportIDs []string,
	reportIDSet map[string]struct{},
) ([]investigator.CandidateReviewEvent, bool, error) {
	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/report_review_history")
	if err != nil {
		log.Printf("supabase investigator candidate history has an invalid endpoint")
		return nil, false, ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("report_id", "in.("+joinCandidateIDs(reportIDs)+")")
	query.Set("select", "id,report_id,previous_status,new_status,notes,created_at")
	query.Set("order", "created_at.desc,id.desc")
	query.Set("limit", "100")
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		log.Printf("supabase investigator candidate history request could not be created: %v", err)
		return nil, false, ErrUnavailable
	}
	repository.setServiceHeaders(request)
	response, err := repository.client.Do(request)
	if err != nil {
		log.Printf("supabase investigator candidate history request failed: %v", err)
		return nil, false, ErrUnavailable
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxCandidateResponseSize+1))
	if err != nil || len(body) > maxCandidateResponseSize {
		log.Printf("supabase investigator candidate history response could not be read or exceeded its size limit")
		return nil, false, ErrUnavailable
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		if isMissingReviewHistoryTable(response.StatusCode, body) {
			log.Printf("supabase investigator candidate history is unavailable; apply migration 20261203134000_create_report_review_history.sql")
			return []investigator.CandidateReviewEvent{}, false, nil
		}
		logSupabaseResponseFailure("investigator candidate history", response.StatusCode, body)
		return nil, false, ErrUnavailable
	}

	var rows []struct {
		ID             string `json:"id"`
		ReportID       string `json:"report_id"`
		PreviousStatus string `json:"previous_status"`
		Status         string `json:"new_status"`
		Notes          string `json:"notes"`
		CreatedAt      string `json:"created_at"`
	}
	if err := json.Unmarshal(body, &rows); err != nil || rows == nil {
		log.Printf("supabase investigator candidate history response is invalid")
		return nil, false, ErrUnavailable
	}
	history := make([]investigator.CandidateReviewEvent, 0, len(rows))
	for _, row := range rows {
		createdAt, parseErr := time.Parse(time.RFC3339Nano, row.CreatedAt)
		_, relatedReport := reportIDSet[row.ReportID]
		if parseErr != nil || !candidateReportIDPattern.MatchString(row.ID) || !relatedReport ||
			!validStoredStatus(row.PreviousStatus) || !validStoredStatus(row.Status) {
			log.Printf("supabase investigator candidate history contains an invalid row")
			return nil, false, ErrUnavailable
		}
		history = append(history, investigator.CandidateReviewEvent{
			ID:             row.ID,
			ReportID:       row.ReportID,
			PreviousStatus: row.PreviousStatus,
			Status:         row.Status,
			Notes:          row.Notes,
			CreatedAt:      createdAt,
		})
	}
	return history, true, nil
}

func validWebsiteCandidate(candidate investigator.WebsiteCandidate) bool {
	normalized, err := websitecheck.NormalizeTarget("https://" + candidate.Domain)
	if err != nil || normalized.Domain != candidate.Domain ||
		candidate.ReportCount < 1 ||
		candidate.VerifiedReportCount < 0 ||
		candidate.UnverifiedReportCount < 0 ||
		candidate.VerifiedReportCount+candidate.UnverifiedReportCount != candidate.ReportCount ||
		candidate.LatestReportAt.IsZero() ||
		candidate.Categories == nil ||
		candidate.StatusCounts == nil {
		return false
	}

	categoryTotal := 0
	categories := make(map[string]struct{}, len(candidate.Categories))
	for _, category := range candidate.Categories {
		if !validStoredCategory(category.Category) || category.Count < 1 {
			return false
		}
		if _, exists := categories[category.Category]; exists {
			return false
		}
		categories[category.Category] = struct{}{}
		categoryTotal += category.Count
	}
	statusTotal := 0
	statuses := make(map[string]struct{}, len(candidate.StatusCounts))
	for _, status := range candidate.StatusCounts {
		if !validStoredStatus(status.Status) || status.Count < 1 {
			return false
		}
		if _, exists := statuses[status.Status]; exists {
			return false
		}
		statuses[status.Status] = struct{}{}
		statusTotal += status.Count
	}
	return categoryTotal == candidate.ReportCount && statusTotal == candidate.ReportCount
}

func validCandidateReport(report investigator.ReportSummary, expectedDomain string) bool {
	if !candidateReportIDPattern.MatchString(report.ID) ||
		!validStoredCategory(report.Category) ||
		!validStoredStatus(report.Status) ||
		report.CreatedAt.IsZero() {
		return false
	}
	target, err := websitecheck.NormalizeTarget(report.URL)
	return err == nil && target.Domain == expectedDomain
}

func optionalCandidateFilter(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func joinCandidateIDs(reportIDs []string) string {
	result := ""
	for index, reportID := range reportIDs {
		if index > 0 {
			result += ","
		}
		result += reportID
	}
	return result
}
