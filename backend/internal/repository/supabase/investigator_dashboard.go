package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"sync"
	"time"

	"laporaman/backend/internal/investigator"
)

var dashboardCountStatuses = []string{
	"pending_review",
	"under_review",
	"internally_verified",
	"need_more_information",
	"duplicate",
	"completed",
}

func (repository *ReportsRepository) LoadDashboard(
	ctx context.Context,
) (investigator.DashboardData, error) {
	if repository.baseURL == "" || repository.apiKey == "" {
		return investigator.DashboardData{}, ErrUnavailable
	}

	type countResult struct {
		status string
		count  int
		err    error
	}
	counts := make(chan countResult, len(dashboardCountStatuses)+1)
	var wait sync.WaitGroup
	loadCount := func(status string) {
		defer wait.Done()
		count, err := repository.countInvestigatorReports(ctx, status)
		counts <- countResult{status: status, count: count, err: err}
	}
	wait.Add(len(dashboardCountStatuses) + 1)
	go loadCount("")
	for _, status := range dashboardCountStatuses {
		go loadCount(status)
	}
	go func() {
		wait.Wait()
		close(counts)
	}()

	statusCounts := make(map[string]int, len(dashboardCountStatuses))
	total := 0
	for result := range counts {
		if result.err != nil {
			return investigator.DashboardData{}, ErrUnavailable
		}
		if result.status == "" {
			total = result.count
		} else {
			statusCounts[result.status] = result.count
		}
	}

	recent, err := repository.loadInvestigatorReports(ctx, "", 5, "created_at.desc")
	if err != nil {
		return investigator.DashboardData{}, err
	}
	candidates, err := repository.loadInvestigatorReports(
		ctx,
		"pending_review,under_review,need_more_information",
		10,
		"created_at.asc",
	)
	if err != nil {
		return investigator.DashboardData{}, err
	}
	sort.SliceStable(candidates, func(left, right int) bool {
		leftPriority := candidatePriority(candidates[left].Status)
		rightPriority := candidatePriority(candidates[right].Status)
		if leftPriority != rightPriority {
			return leftPriority < rightPriority
		}
		return candidates[left].CreatedAt.Before(candidates[right].CreatedAt)
	})

	return investigator.DashboardData{
		Stats: investigator.DashboardStats{
			TotalReports:        total,
			PendingReview:       statusCounts["pending_review"],
			UnderReview:         statusCounts["under_review"],
			CompletedReview:     statusCounts["internally_verified"] + statusCounts["duplicate"] + statusCounts["completed"],
			NeedMoreInformation: statusCounts["need_more_information"],
		},
		RecentReports: recent,
		Candidates:    candidates,
	}, nil
}

func candidatePriority(status string) int {
	switch status {
	case "pending_review":
		return 0
	case "under_review":
		return 1
	case "need_more_information":
		return 2
	default:
		return 3
	}
}

func (repository *ReportsRepository) countInvestigatorReports(
	ctx context.Context,
	status string,
) (int, error) {
	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/reports")
	if err != nil {
		return 0, ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("select", "id")
	if status != "" {
		query.Set("status", "eq."+status)
	}
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodHead, endpoint.String(), nil)
	if err != nil {
		return 0, ErrUnavailable
	}
	repository.setServiceHeaders(request)
	request.Header.Set("Prefer", "count=exact")
	request.Header.Set("Range", "0-0")

	response, err := repository.client.Do(request)
	if err != nil {
		return 0, ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return 0, ErrUnavailable
	}
	return reportCount(response.Header.Get("Content-Range"))
}

func (repository *ReportsRepository) loadInvestigatorReports(
	ctx context.Context,
	statuses string,
	limit int,
	order string,
) ([]investigator.ReportSummary, error) {
	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/reports")
	if err != nil {
		return nil, ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("select", "id,url,category,status,created_at")
	query.Set("limit", strconv.Itoa(limit))
	query.Set("order", order)
	if statuses != "" {
		query.Set("status", "in.("+statuses+")")
	}
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, ErrUnavailable
	}
	repository.setServiceHeaders(request)

	response, err := repository.client.Do(request)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, ErrUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil || len(body) > maxResponseSize {
		return nil, ErrUnavailable
	}

	var rows []struct {
		ID        string `json:"id"`
		URL       string `json:"url"`
		Category  string `json:"category"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, ErrUnavailable
	}
	reports := make([]investigator.ReportSummary, 0, len(rows))
	for _, row := range rows {
		createdAt, err := time.Parse(time.RFC3339Nano, row.CreatedAt)
		if err != nil || row.ID == "" || row.URL == "" || row.Category == "" || !validStoredStatus(row.Status) {
			return nil, ErrUnavailable
		}
		if statuses != "" && row.Status != "pending_review" &&
			row.Status != "under_review" && row.Status != "need_more_information" {
			return nil, errors.New("unexpected candidate status")
		}
		reports = append(reports, investigator.ReportSummary{
			ID:        row.ID,
			URL:       row.URL,
			Category:  row.Category,
			Status:    row.Status,
			CreatedAt: createdAt,
		})
	}
	return reports, nil
}

func (repository *ReportsRepository) FindInvestigatorReport(
	ctx context.Context,
	reportID string,
) (investigator.ReportDetail, error) {
	if repository.baseURL == "" || repository.apiKey == "" {
		return investigator.ReportDetail{}, ErrUnavailable
	}
	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/reports")
	if err != nil {
		log.Printf("supabase investigator report detail: invalid endpoint configuration")
		return investigator.ReportDetail{}, ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("id", "eq."+reportID)
	query.Set("select", "id,url,category,description,status,created_at,updated_at")
	query.Set("limit", "2")
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		log.Printf("supabase investigator report detail: could not create request: %v", err)
		return investigator.ReportDetail{}, ErrUnavailable
	}
	repository.setServiceHeaders(request)
	response, err := repository.client.Do(request)
	if err != nil {
		log.Printf("supabase investigator report detail request failed: %v", err)
		return investigator.ReportDetail{}, ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		body, readErr := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
		if readErr != nil {
			log.Printf("supabase investigator report detail error response could not be read: %v", readErr)
		} else {
			logSupabaseResponseFailure("investigator report detail", response.StatusCode, body)
		}
		return investigator.ReportDetail{}, ErrUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil {
		log.Printf("supabase investigator report detail response could not be read: %v", err)
		return investigator.ReportDetail{}, ErrUnavailable
	}
	if len(body) > maxResponseSize {
		log.Printf("supabase investigator report detail response exceeded size limit")
		return investigator.ReportDetail{}, ErrUnavailable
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
	if err := json.Unmarshal(body, &rows); err != nil {
		log.Printf("supabase investigator report detail response is invalid: %v", err)
		return investigator.ReportDetail{}, ErrUnavailable
	}
	if len(rows) == 0 {
		return investigator.ReportDetail{}, investigator.ErrNotFound
	}
	if len(rows) != 1 {
		log.Printf("supabase investigator report detail returned an unexpected row count: %d", len(rows))
		return investigator.ReportDetail{}, ErrUnavailable
	}
	row := rows[0]
	createdAt, err := time.Parse(time.RFC3339Nano, row.CreatedAt)
	if err != nil {
		log.Printf("supabase investigator report detail has an invalid created_at value")
		return investigator.ReportDetail{}, ErrUnavailable
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, row.UpdatedAt)
	if err != nil || row.ID == "" || row.URL == "" || row.Category == "" || !validStoredStatus(row.Status) {
		log.Printf("supabase investigator report detail contains invalid report fields")
		return investigator.ReportDetail{}, ErrUnavailable
	}
	description := ""
	if row.Description != nil {
		description = *row.Description
	}
	reviewHistory, historyAvailable, err := repository.findInvestigatorReportHistory(ctx, reportID)
	if err != nil {
		return investigator.ReportDetail{}, err
	}
	return investigator.ReportDetail{
		ID:                     row.ID,
		URL:                    row.URL,
		Category:               row.Category,
		Description:            description,
		Status:                 row.Status,
		CreatedAt:              createdAt,
		UpdatedAt:              updatedAt,
		ReviewHistory:          reviewHistory,
		ReviewHistoryAvailable: historyAvailable,
	}, nil
}
