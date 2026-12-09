package virustotal

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const dummyAPIKey = "dummy-test-api-key"

func TestGetDomainSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/domains/example.com" {
			t.Fatalf("path = %s, want /domains/example.com", r.URL.Path)
		}
		if got := r.Header.Get("x-apikey"); got != dummyAPIKey {
			t.Fatalf("x-apikey = %q, want %q", got, dummyAPIKey)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"data": {
				"id": "example.com",
				"type": "domain",
				"attributes": {
					"reputation": -12,
					"last_analysis_date": 1700000000,
					"registrar": "Example Registrar",
					"categories": {
						"Forcepoint ThreatSeeker": "phishing"
					},
					"total_votes": {
						"harmless": 3,
						"malicious": 15
					},
					"last_analysis_stats": {
						"malicious": 5,
						"suspicious": 2,
						"harmless": 60,
						"undetected": 18,
						"timeout": 1
					}
				}
			}
		}`))
	}))
	defer server.Close()

	client := NewClient(dummyAPIKey, WithBaseURL(server.URL))
	report, err := client.GetDomain(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("GetDomain returned unexpected error: %v", err)
	}

	if report.Domain != "example.com" {
		t.Errorf("Domain = %q, want %q", report.Domain, "example.com")
	}
	if report.Reputation != -12 {
		t.Errorf("Reputation = %d, want -12", report.Reputation)
	}
	if report.LastAnalysisDate != 1700000000 {
		t.Errorf("LastAnalysisDate = %d, want 1700000000", report.LastAnalysisDate)
	}
	if report.Stats.Malicious != 5 || report.Stats.Suspicious != 2 ||
		report.Stats.Harmless != 60 || report.Stats.Undetected != 18 ||
		report.Stats.Timeout != 1 {
		t.Errorf("unexpected Stats: %+v", report.Stats)
	}
	if report.Registrar != "Example Registrar" {
		t.Errorf("Registrar = %q, want %q", report.Registrar, "Example Registrar")
	}
	if report.TotalVotes == nil || report.TotalVotes.Malicious != 15 || report.TotalVotes.Harmless != 3 {
		t.Errorf("unexpected TotalVotes: %+v", report.TotalVotes)
	}
	if report.Categories["Forcepoint ThreatSeeker"] != "phishing" {
		t.Errorf("unexpected Categories: %+v", report.Categories)
	}
}

func TestGetDomainMissingAPIKey(t *testing.T) {
	client := NewClient("   ")
	_, err := client.GetDomain(context.Background(), "example.com")
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("error = %v, want ErrMissingAPIKey", err)
	}
}

func TestGetDomainStatusErrors(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantErr    error
	}{
		{name: "400 bad request", statusCode: http.StatusBadRequest, wantErr: ErrInvalidRequest},
		{name: "401 unauthorized", statusCode: http.StatusUnauthorized, wantErr: ErrUnauthorized},
		{name: "403 forbidden", statusCode: http.StatusForbidden, wantErr: ErrForbidden},
		{name: "404 not found", statusCode: http.StatusNotFound, wantErr: ErrNotFound},
		{name: "429 rate limited", statusCode: http.StatusTooManyRequests, wantErr: ErrRateLimited},
		{name: "500 internal server error", statusCode: http.StatusInternalServerError, wantErr: ErrProviderUnavailable},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.statusCode)
			}))
			defer server.Close()

			client := NewClient(dummyAPIKey, WithBaseURL(server.URL))
			_, err := client.GetDomain(context.Background(), "example.com")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestGetDomainInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{invalid-json`))
	}))
	defer server.Close()

	client := NewClient(dummyAPIKey, WithBaseURL(server.URL))
	_, err := client.GetDomain(context.Background(), "example.com")
	if !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("error = %v, want ErrInvalidResponse", err)
	}
}

func TestGetDomainTimeoutAndCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(200 * time.Millisecond):
			w.WriteHeader(http.StatusOK)
		case <-r.Context().Done():
		}
	}))
	defer server.Close()

	t.Run("context timeout", func(t *testing.T) {
		client := NewClient(dummyAPIKey, WithBaseURL(server.URL))
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := client.GetDomain(ctx, "example.com")
		if !errors.Is(err, ErrTimeout) {
			t.Fatalf("error = %v, want ErrTimeout", err)
		}
	})

	t.Run("context cancelled", func(t *testing.T) {
		client := NewClient(dummyAPIKey, WithBaseURL(server.URL))
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := client.GetDomain(ctx, "example.com")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
	})
}
