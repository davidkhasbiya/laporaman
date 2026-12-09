package virustotal

import (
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
)

const (
	DefaultBaseURL  = "https://www.virustotal.com/api/v3"
	DefaultTimeout  = 8 * time.Second
	maxResponseSize = 1024 * 1024 // 1 MiB
)

var (
	ErrMissingAPIKey       = errors.New("virustotal API key is not configured")
	ErrInvalidRequest      = errors.New("virustotal rejected the domain request")
	ErrUnauthorized        = errors.New("virustotal authentication failed")
	ErrForbidden           = errors.New("virustotal access is forbidden")
	ErrNotFound            = errors.New("virustotal domain report was not found")
	ErrRateLimited         = errors.New("virustotal rate limit exceeded")
	ErrProviderUnavailable = errors.New("virustotal service is unavailable")
	ErrTimeout             = errors.New("virustotal request timed out")
	ErrNetwork             = errors.New("virustotal network request failed")
	ErrInvalidResponse     = errors.New("virustotal returned an invalid response")
)

// AnalysisStats holds the detection counts from VirusTotal last_analysis_stats.
type AnalysisStats struct {
	Malicious  int `json:"malicious"`
	Suspicious int `json:"suspicious"`
	Harmless   int `json:"harmless"`
	Undetected int `json:"undetected"`
	Timeout    int `json:"timeout"`
}

// TotalVotes holds community vote counts from VirusTotal.
type TotalVotes struct {
	Harmless  int `json:"harmless"`
	Malicious int `json:"malicious"`
}

// DomainReport represents the mapped VirusTotal v3 domain analysis result.
type DomainReport struct {
	Domain           string            `json:"domain"`
	Reputation       int               `json:"reputation"`
	Stats            AnalysisStats     `json:"last_analysis_stats"`
	LastAnalysisDate int64             `json:"last_analysis_date"`
	Categories       map[string]string `json:"categories,omitempty"`
	Registrar        string            `json:"registrar,omitempty"`
	TotalVotes       *TotalVotes       `json:"total_votes,omitempty"`
}

type apiDomainResponse struct {
	Data struct {
		ID         string `json:"id"`
		Attributes struct {
			Reputation        int               `json:"reputation"`
			LastAnalysisStats AnalysisStats     `json:"last_analysis_stats"`
			LastAnalysisDate  int64             `json:"last_analysis_date"`
			Categories        map[string]string `json:"categories"`
			Registrar         string            `json:"registrar"`
			TotalVotes        *TotalVotes       `json:"total_votes"`
		} `json:"attributes"`
	} `json:"data"`
}

// Option configures a VirusTotal Client.
type Option func(*Client)

// WithBaseURL overrides the default VirusTotal API base URL (useful for testing).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		if trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/"); trimmed != "" {
			c.baseURL = trimmed
		}
	}
}

// WithHTTPClient overrides the default http.Client (useful for testing).
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// Client is a VirusTotal API v3 HTTP client.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new VirusTotal API v3 client with an 8-second default timeout.
func NewClient(apiKey string, opts ...Option) *Client {
	client := &Client{
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: DefaultBaseURL,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(client)
		}
	}
	return client
}

// GetDomain fetches the VirusTotal v3 domain report for the given domain.
func (c *Client) GetDomain(ctx context.Context, domain string) (DomainReport, error) {
	if c.apiKey == "" {
		return DomainReport{}, ErrMissingAPIKey
	}
	trimmedDomain := strings.TrimSpace(domain)
	if trimmedDomain == "" {
		return DomainReport{}, ErrInvalidRequest
	}

	endpoint := fmt.Sprintf("%s/domains/%s", c.baseURL, url.PathEscape(trimmedDomain))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return DomainReport{}, ErrInvalidRequest
	}
	req.Header.Set("x-apikey", c.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return DomainReport{}, classifyRequestError(ctx, err)
	}
	defer resp.Body.Close()

	if err := mapStatusError(resp.StatusCode); err != nil {
		return DomainReport{}, err
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return DomainReport{}, classifyRequestError(ctx, err)
	}
	if len(body) > maxResponseSize {
		return DomainReport{}, ErrInvalidResponse
	}

	var parsed apiDomainResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return DomainReport{}, ErrInvalidResponse
	}

	domainID := strings.TrimSpace(parsed.Data.ID)
	if domainID == "" {
		domainID = trimmedDomain
	}

	return DomainReport{
		Domain:           domainID,
		Reputation:       parsed.Data.Attributes.Reputation,
		Stats:            parsed.Data.Attributes.LastAnalysisStats,
		LastAnalysisDate: parsed.Data.Attributes.LastAnalysisDate,
		Categories:       parsed.Data.Attributes.Categories,
		Registrar:        parsed.Data.Attributes.Registrar,
		TotalVotes:       parsed.Data.Attributes.TotalVotes,
	}, nil
}

func mapStatusError(statusCode int) error {
	switch {
	case statusCode >= 200 && statusCode < 300:
		return nil
	case statusCode == http.StatusBadRequest:
		return ErrInvalidRequest
	case statusCode == http.StatusUnauthorized:
		return ErrUnauthorized
	case statusCode == http.StatusForbidden:
		return ErrForbidden
	case statusCode == http.StatusNotFound:
		return ErrNotFound
	case statusCode == http.StatusTooManyRequests:
		return ErrRateLimited
	case statusCode >= 500:
		return ErrProviderUnavailable
	default:
		return ErrInvalidResponse
	}
}

func classifyRequestError(ctx context.Context, err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ErrTimeout
	}
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return context.Canceled
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return ErrTimeout
	}
	return ErrNetwork
}
