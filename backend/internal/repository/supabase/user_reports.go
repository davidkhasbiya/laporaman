package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"laporaman/backend/internal/reports"
)

func (repository *ReportsRepository) ListReports(
	ctx context.Context,
	userID string,
	filter reports.ReportListFilter,
) (reports.ReportPage, error) {
	if repository.baseURL == "" || repository.apiKey == "" {
		return reports.ReportPage{}, reports.ErrUnavailable
	}

	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/reports")
	if err != nil {
		return reports.ReportPage{}, reports.ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("user_id", "eq."+userID)
	query.Set("select", "id,url,category,status,created_at")
	query.Set("order", "created_at.desc")
	query.Set("limit", strconv.Itoa(filter.Limit))
	query.Set("offset", strconv.Itoa((filter.Page-1)*filter.Limit))
	if filter.Status != "" {
		query.Set("status", "eq."+filter.Status)
	}
	if filter.Search != "" {
		query.Set("normalized_url", "ilike.*"+filter.Search+"*")
	}
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return reports.ReportPage{}, reports.ErrUnavailable
	}
	repository.setServiceHeaders(request)
	request.Header.Set("Prefer", "count=exact")

	response, err := repository.client.Do(request)
	if err != nil {
		return reports.ReportPage{}, reports.ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return reports.ReportPage{}, reports.ErrUnavailable
	}
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil || len(responseBody) > maxResponseSize {
		return reports.ReportPage{}, reports.ErrUnavailable
	}

	total, err := reportCount(response.Header.Get("Content-Range"))
	if err != nil {
		return reports.ReportPage{}, reports.ErrUnavailable
	}
	var rows []struct {
		ID        string `json:"id"`
		URL       string `json:"url"`
		Category  string `json:"category"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(responseBody, &rows); err != nil {
		return reports.ReportPage{}, reports.ErrUnavailable
	}

	items := make([]reports.ReportSummary, 0, len(rows))
	for _, row := range rows {
		createdAt, err := time.Parse(time.RFC3339Nano, row.CreatedAt)
		if err != nil || row.ID == "" || row.URL == "" || row.Category == "" || !validStoredStatus(row.Status) {
			return reports.ReportPage{}, reports.ErrUnavailable
		}
		items = append(items, reports.ReportSummary{
			ID:        row.ID,
			URL:       row.URL,
			Category:  row.Category,
			Status:    row.Status,
			CreatedAt: createdAt,
		})
	}
	return reports.ReportPage{
		Items: items,
		Pagination: reports.ReportPagination{
			Page:  filter.Page,
			Limit: filter.Limit,
			Total: total,
		},
	}, nil
}

func (repository *ReportsRepository) FindOwnedReport(
	ctx context.Context,
	userID string,
	reportID string,
) (reports.ReportDetail, error) {
	if repository.baseURL == "" || repository.apiKey == "" {
		return reports.ReportDetail{}, reports.ErrUnavailable
	}

	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/reports")
	if err != nil {
		return reports.ReportDetail{}, reports.ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("id", "eq."+reportID)
	query.Set("user_id", "eq."+userID)
	query.Set("select", "id,url,category,description,status,created_at,updated_at")
	query.Set("limit", "2")
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return reports.ReportDetail{}, reports.ErrUnavailable
	}
	repository.setServiceHeaders(request)

	response, err := repository.client.Do(request)
	if err != nil {
		return reports.ReportDetail{}, reports.ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return reports.ReportDetail{}, reports.ErrUnavailable
	}
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil || len(responseBody) > maxResponseSize {
		return reports.ReportDetail{}, reports.ErrUnavailable
	}
	var rows []struct {
		ID          string  `json:"id"`
		URL         string  `json:"url"`
		Category    string  `json:"category"`
		Description *string `json:"description"`
		Status      string  `json:"status"`
		CreatedAt   string  `json:"created_at"`
		UpdatedAt   string  `json:"updated_at"`
	}
	if err := json.Unmarshal(responseBody, &rows); err != nil {
		return reports.ReportDetail{}, reports.ErrUnavailable
	}
	if len(rows) == 0 {
		return reports.ReportDetail{}, reports.ErrNotFound
	}
	if len(rows) != 1 {
		return reports.ReportDetail{}, reports.ErrUnavailable
	}
	row := rows[0]
	createdAt, err := time.Parse(time.RFC3339Nano, row.CreatedAt)
	if err != nil {
		return reports.ReportDetail{}, reports.ErrUnavailable
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, row.UpdatedAt)
	if err != nil || row.ID == "" || row.URL == "" || row.Category == "" || !validStoredStatus(row.Status) {
		return reports.ReportDetail{}, reports.ErrUnavailable
	}
	description := ""
	if row.Description != nil {
		description = *row.Description
	}
	return reports.ReportDetail{
		ID:          row.ID,
		URL:         row.URL,
		Category:    row.Category,
		Description: description,
		Status:      row.Status,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

func reportCount(contentRange string) (int, error) {
	_, countText, found := strings.Cut(contentRange, "/")
	if !found || countText == "*" {
		return 0, errors.New("missing exact report count")
	}
	count, err := strconv.Atoi(countText)
	if err != nil || count < 0 {
		return 0, errors.New("invalid report count")
	}
	return count, nil
}

func validStoredStatus(status string) bool {
	switch status {
	case "pending_review", "under_review", "internally_verified",
		"need_more_information", "duplicate", "completed":
		return true
	default:
		return false
	}
}
