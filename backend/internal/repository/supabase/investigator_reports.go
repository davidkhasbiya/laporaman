package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"laporaman/backend/internal/investigator"
)

func (repository *ReportsRepository) ListInvestigatorReports(
	ctx context.Context,
	filter investigator.ReportListFilter,
) (investigator.ReportListData, error) {
	if repository.baseURL == "" || repository.apiKey == "" {
		return investigator.ReportListData{}, investigator.ErrUnavailable
	}

	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/reports")
	if err != nil {
		return investigator.ReportListData{}, investigator.ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("select", "id,url,category,status,created_at")
	query.Set("order", "created_at.desc,id.desc")
	query.Set("limit", strconv.Itoa(filter.Limit))
	query.Set("offset", strconv.Itoa((filter.Page-1)*filter.Limit))
	if filter.Query != "" {
		query.Set("url", "ilike.*"+filter.Query+"*")
	}
	if filter.Status != "" {
		query.Set("status", "eq."+filter.Status)
	}
	if filter.Category != "" {
		query.Set("category", "eq."+filter.Category)
	}
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return investigator.ReportListData{}, investigator.ErrUnavailable
	}
	repository.setServiceHeaders(request)
	request.Header.Set("Prefer", "count=exact")

	response, err := repository.client.Do(request)
	if err != nil {
		return investigator.ReportListData{}, investigator.ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return investigator.ReportListData{}, investigator.ErrUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil || len(body) > maxResponseSize {
		return investigator.ReportListData{}, investigator.ErrUnavailable
	}
	total, err := reportCount(response.Header.Get("Content-Range"))
	if err != nil {
		return investigator.ReportListData{}, investigator.ErrUnavailable
	}

	var rows []struct {
		ID        string `json:"id"`
		URL       string `json:"url"`
		Category  string `json:"category"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return investigator.ReportListData{}, investigator.ErrUnavailable
	}
	items := make([]investigator.ReportSummary, 0, len(rows))
	for _, row := range rows {
		createdAt, err := time.Parse(time.RFC3339Nano, row.CreatedAt)
		if err != nil || row.ID == "" || row.URL == "" ||
			!validStoredCategory(row.Category) || !validStoredStatus(row.Status) {
			return investigator.ReportListData{}, investigator.ErrUnavailable
		}
		items = append(items, investigator.ReportSummary{
			ID:        row.ID,
			URL:       row.URL,
			Category:  row.Category,
			Status:    row.Status,
			CreatedAt: createdAt,
		})
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total-1)/filter.Limit + 1
	}
	return investigator.ReportListData{
		Items: items,
		Pagination: investigator.ReportListPagination{
			Page:       filter.Page,
			Limit:      filter.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func validStoredCategory(category string) bool {
	switch category {
	case "online_gambling", "phishing", "digital_fraud", "other":
		return true
	default:
		return false
	}
}

func (repository *ReportsRepository) findInvestigatorReportHistory(
	ctx context.Context,
	reportID string,
) ([]investigator.ReviewEvent, bool, error) {
	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/report_review_history")
	if err != nil {
		log.Printf("supabase investigator report history: invalid endpoint configuration")
		return nil, false, ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("report_id", "eq."+reportID)
	query.Set("select", "id,previous_status,new_status,notes,created_at")
	query.Set("order", "created_at.desc,id.desc")
	query.Set("limit", "100")
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		log.Printf("supabase investigator report history: could not create request: %v", err)
		return nil, false, ErrUnavailable
	}
	repository.setServiceHeaders(request)
	response, err := repository.client.Do(request)
	if err != nil {
		log.Printf("supabase investigator report history request failed: %v", err)
		return nil, false, ErrUnavailable
	}
	defer response.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if readErr != nil {
		log.Printf("supabase investigator report history response could not be read: %v", readErr)
		return nil, false, ErrUnavailable
	}
	if len(body) > maxResponseSize {
		log.Printf("supabase investigator report history response exceeded size limit")
		return nil, false, ErrUnavailable
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		if isMissingReviewHistoryTable(response.StatusCode, body) {
			log.Printf("supabase investigator report history is unavailable; apply migration 20261203134000_create_report_review_history.sql")
			return []investigator.ReviewEvent{}, false, nil
		}
		logSupabaseResponseFailure("investigator report history", response.StatusCode, body)
		return nil, false, ErrUnavailable
	}

	var rows []struct {
		ID             string `json:"id"`
		PreviousStatus string `json:"previous_status"`
		Status         string `json:"new_status"`
		Notes          string `json:"notes"`
		CreatedAt      string `json:"created_at"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		log.Printf("supabase investigator report history response is invalid: %v", err)
		return nil, false, ErrUnavailable
	}
	history := make([]investigator.ReviewEvent, 0, len(rows))
	for _, row := range rows {
		createdAt, err := time.Parse(time.RFC3339Nano, row.CreatedAt)
		if err != nil || row.ID == "" || !validStoredStatus(row.PreviousStatus) ||
			!validStoredStatus(row.Status) || strings.TrimSpace(row.Notes) == "" {
			log.Printf("supabase investigator report history contains an invalid row")
			return nil, false, ErrUnavailable
		}
		history = append(history, investigator.ReviewEvent{
			ID:             row.ID,
			PreviousStatus: row.PreviousStatus,
			Status:         row.Status,
			Notes:          row.Notes,
			CreatedAt:      createdAt,
		})
	}
	return history, true, nil
}

func isMissingReviewHistoryTable(statusCode int, body []byte) bool {
	if statusCode != http.StatusNotFound && statusCode != http.StatusBadRequest {
		return false
	}
	var responseError struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &responseError); err != nil {
		return false
	}
	return responseError.Code == "PGRST205" || responseError.Code == "42P01"
}

func logSupabaseResponseFailure(operation string, statusCode int, body []byte) {
	var responseError struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(body, &responseError)
	if responseError.Code == "" {
		log.Printf("supabase %s failed: http_status=%d", operation, statusCode)
		return
	}
	log.Printf("supabase %s failed: http_status=%d code=%s", operation, statusCode, responseError.Code)
}

func (repository *ReportsRepository) UpdateInvestigatorReportReview(
	ctx context.Context,
	reportID string,
	investigatorID string,
	expectedStatus string,
	review investigator.UpdateReviewRequest,
) (investigator.ReviewUpdate, error) {
	if repository.baseURL == "" || repository.apiKey == "" {
		return investigator.ReviewUpdate{}, ErrUnavailable
	}
	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/rpc/update_report_review")
	if err != nil {
		return investigator.ReviewUpdate{}, ErrUnavailable
	}
	body, err := json.Marshal(map[string]string{
		"p_report_id":       reportID,
		"p_investigator_id": investigatorID,
		"p_expected_status": expectedStatus,
		"p_new_status":      review.Status,
		"p_notes":           review.Notes,
	})
	if err != nil {
		return investigator.ReviewUpdate{}, ErrUnavailable
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return investigator.ReviewUpdate{}, ErrUnavailable
	}
	repository.setServiceHeaders(request)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	response, err := repository.client.Do(request)
	if err != nil {
		return investigator.ReviewUpdate{}, ErrUnavailable
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil || len(responseBody) > maxResponseSize {
		return investigator.ReviewUpdate{}, ErrUnavailable
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		var databaseError struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(responseBody, &databaseError)
		switch {
		case response.StatusCode == http.StatusNotFound || databaseError.Code == "P0002":
			return investigator.ReviewUpdate{}, investigator.ErrNotFound
		case response.StatusCode == http.StatusConflict || databaseError.Code == "40001":
			return investigator.ReviewUpdate{}, investigator.ErrConflict
		case response.StatusCode == http.StatusBadRequest || databaseError.Code == "22023":
			return investigator.ReviewUpdate{}, investigator.ErrInvalidReview
		default:
			return investigator.ReviewUpdate{}, ErrUnavailable
		}
	}

	var rows []investigator.ReviewUpdate
	if err := json.Unmarshal(responseBody, &rows); err != nil || len(rows) != 1 {
		return investigator.ReviewUpdate{}, ErrUnavailable
	}
	result := rows[0]
	if result.ID == "" || result.ReportID != reportID ||
		result.PreviousStatus != expectedStatus || result.Status != review.Status ||
		result.Notes != review.Notes || result.CreatedAt.IsZero() || result.UpdatedAt.IsZero() {
		return investigator.ReviewUpdate{}, ErrUnavailable
	}
	return result, nil
}
