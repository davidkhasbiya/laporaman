package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"laporaman/backend/internal/websitecheck"
)

var ErrUnavailable = errors.New("internal report source is unavailable")

const maxResponseSize = 64 * 1024

type ReportsRepository struct {
	baseURL  string
	endpoint string
	apiKey   string
	client   *http.Client
}

type domainReportsResponse struct {
	TotalReports         int      `json:"total_reports"`
	VerifiedReports      int      `json:"verified_reports"`
	UnverifiedReports    int      `json:"unverified_reports"`
	VerifiedCategories   []string `json:"verified_categories"`
	UnverifiedCategories []string `json:"unverified_categories"`
}

func NewReportsRepository(supabaseURL, serviceRoleKey string) *ReportsRepository {
	baseURL, _ := supabaseBaseURL(supabaseURL)
	endpoint, _ := rpcEndpoint(supabaseURL)
	return &ReportsRepository{
		baseURL:  baseURL,
		endpoint: endpoint,
		apiKey:   strings.TrimSpace(serviceRoleKey),
		client: &http.Client{
			Timeout: 5 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (repository *ReportsRepository) CheckDomain(
	ctx context.Context,
	domain string,
) (websitecheck.InternalReportSummary, error) {
	if repository.endpoint == "" || repository.apiKey == "" {
		return websitecheck.InternalReportSummary{}, ErrUnavailable
	}

	body, err := json.Marshal(map[string]string{"p_domain": domain})
	if err != nil {
		return websitecheck.InternalReportSummary{}, ErrUnavailable
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		repository.endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return websitecheck.InternalReportSummary{}, ErrUnavailable
	}
	request.Header.Set("apikey", repository.apiKey)
	request.Header.Set("Authorization", "Bearer "+repository.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := repository.client.Do(request)
	if err != nil {
		return websitecheck.InternalReportSummary{}, ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return websitecheck.InternalReportSummary{}, ErrUnavailable
	}

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil || len(responseBody) > maxResponseSize {
		return websitecheck.InternalReportSummary{}, ErrUnavailable
	}

	var rows []domainReportsResponse
	if err := json.Unmarshal(responseBody, &rows); err != nil || len(rows) != 1 {
		return websitecheck.InternalReportSummary{}, ErrUnavailable
	}

	row := rows[0]
	if row.TotalReports < 0 ||
		row.VerifiedReports < 0 ||
		row.UnverifiedReports < 0 ||
		row.VerifiedReports+row.UnverifiedReports != row.TotalReports {
		return websitecheck.InternalReportSummary{}, ErrUnavailable
	}

	return websitecheck.InternalReportSummary{
		TotalReports:         row.TotalReports,
		VerifiedReports:      row.VerifiedReports,
		UnverifiedReports:    row.UnverifiedReports,
		VerifiedCategories:   row.VerifiedCategories,
		UnverifiedCategories: row.UnverifiedCategories,
	}, nil
}

func rpcEndpoint(supabaseURL string) (string, error) {
	baseURL, err := supabaseBaseURL(supabaseURL)
	if err != nil {
		return "", err
	}
	return baseURL + "/rest/v1/rpc/check_domain_reports", nil
}

func supabaseBaseURL(supabaseURL string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(supabaseURL))
	if err != nil ||
		parsed.Host == "" ||
		parsed.User != nil ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" ||
		(parsed.Path != "" && parsed.Path != "/") {
		return "", fmt.Errorf("invalid Supabase URL")
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "https" && !isLoopbackHTTP(parsed) {
		return "", fmt.Errorf("Supabase URL must use HTTPS outside localhost")
	}

	parsed.Path = ""
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String(), nil
}

func isLoopbackHTTP(parsed *url.URL) bool {
	if parsed.Scheme != "http" {
		return false
	}
	hostname := strings.ToLower(parsed.Hostname())
	if hostname == "localhost" {
		return true
	}
	ip := net.ParseIP(hostname)
	return ip != nil && ip.IsLoopback()
}
