package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"laporaman/backend/internal/investigator"
)

func TestListWebsiteCandidatesUsesRPCFiltersAndOmitsSensitiveData(t *testing.T) {
	const serviceKey = "backend-only-service-key"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost ||
			request.URL.Path != "/rest/v1/rpc/list_investigator_candidates" {
			t.Fatalf("unexpected request: %s %s", request.Method, request.URL.Path)
		}
		if request.Header.Get("apikey") != serviceKey ||
			request.Header.Get("Authorization") != "Bearer "+serviceKey {
			t.Fatal("candidate RPC did not use backend service credentials")
		}
		var body struct {
			Query    string `json:"p_query"`
			Status   string `json:"p_status"`
			Category string `json:"p_category"`
			Page     int    `json:"p_page"`
			Limit    int    `json:"p_limit"`
		}
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatalf("decode RPC request: %v", err)
		}
		if body.Query != "example" || body.Status != "under_review" ||
			body.Category != "phishing" || body.Page != 2 || body.Limit != 20 {
			t.Fatalf("unexpected RPC filters: %#v", body)
		}
		_, _ = writer.Write([]byte(`{
			"items":[{
				"domain":"example.com",
				"report_count":2,
				"verified_report_count":0,
				"unverified_report_count":2,
				"categories":[{"category":"phishing","count":2}],
				"status_counts":[{"status":"under_review","count":2}],
				"latest_report_at":"2026-12-04T12:00:00Z",
				"tracking_token_hash":"must-not-be-returned",
				"user_id":"must-not-be-returned"
			}],
			"pagination":{"page":2,"limit":20,"total":21,"total_pages":2}
		}`))
	}))
	defer server.Close()

	result, err := NewReportsRepository(server.URL, serviceKey).ListWebsiteCandidates(
		context.Background(),
		investigator.CandidateListFilter{
			Query: "example", Status: "under_review", Category: "phishing", Page: 2, Limit: 20,
		},
	)
	if err != nil {
		t.Fatalf("ListWebsiteCandidates returned an error: %v", err)
	}
	if result.Pagination.Total != 21 || len(result.Items) != 1 ||
		result.Items[0].Domain != "example.com" || result.Items[0].ReportCount != 2 {
		t.Fatalf("unexpected candidate page: %#v", result)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "tracking_token_hash") || strings.Contains(string(encoded), "user_id") {
		t.Fatalf("candidate response exposed sensitive fields: %s", encoded)
	}
}

func TestFindWebsiteCandidateIncludesRelatedReportsAndReviewHistory(t *testing.T) {
	const serviceKey = "backend-only-service-key"
	const reportID = "a47ac10b-58cc-4372-a567-0e02b2c3d479"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("apikey") != serviceKey ||
			request.Header.Get("Authorization") != "Bearer "+serviceKey {
			t.Fatal("candidate detail request did not use backend service credentials")
		}
		switch request.URL.Path {
		case "/rest/v1/rpc/get_investigator_candidate":
			if request.Method != http.MethodPost {
				t.Fatalf("candidate detail method = %s", request.Method)
			}
			_, _ = writer.Write([]byte(`{
				"domain":"example.com",
				"report_count":1,
				"verified_report_count":0,
				"unverified_report_count":1,
				"categories":[{"category":"phishing","count":1}],
				"status_counts":[{"status":"under_review","count":1}],
				"latest_report_at":"2026-12-04T12:00:00Z",
				"reports":[{
					"id":"` + reportID + `",
					"url":"https://example.com/login",
					"category":"phishing",
					"status":"under_review",
					"created_at":"2026-12-04T12:00:00Z",
					"description":"not included in candidate detail",
					"user_id":"must-not-be-returned"
				}],
				"reports_truncated":false
			}`))
		case "/rest/v1/report_review_history":
			query := request.URL.Query()
			if query.Get("report_id") != "in.("+reportID+")" ||
				query.Get("select") != "id,report_id,previous_status,new_status,notes,created_at" ||
				query.Get("limit") != "100" ||
				strings.Contains(query.Get("select"), "investigator_id") {
				t.Fatalf("unexpected review history query: %s", request.URL.RawQuery)
			}
			_, _ = writer.Write([]byte(`[{
				"id":"b47ac10b-58cc-4372-a567-0e02b2c3d479",
				"report_id":"` + reportID + `",
				"previous_status":"pending_review",
				"new_status":"under_review",
				"notes":"Mulai peninjauan domain.",
				"created_at":"2026-12-04T12:30:00Z",
				"investigator_id":"must-not-be-returned"
			}]`))
		default:
			t.Fatalf("unexpected endpoint %s", request.URL.Path)
		}
	}))
	defer server.Close()

	detail, err := NewReportsRepository(server.URL, serviceKey).
		FindWebsiteCandidate(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("FindWebsiteCandidate returned an error: %v", err)
	}
	if detail.Domain != "example.com" || len(detail.Reports) != 1 ||
		len(detail.ReviewHistory) != 1 || !detail.ReviewHistoryAvailable ||
		detail.ReviewHistory[0].ReportID != reportID {
		t.Fatalf("unexpected candidate detail: %#v", detail)
	}
	encoded, err := json.Marshal(detail)
	if err != nil {
		t.Fatal(err)
	}
	for _, privateField := range []string{"user_id", "investigator_id", "tracking_token", "description"} {
		if strings.Contains(string(encoded), privateField) {
			t.Fatalf("candidate detail exposed private field %q: %s", privateField, encoded)
		}
	}
}

func TestFindWebsiteCandidateAllowsUnavailableHistoryMigrationAndNotFound(t *testing.T) {
	const serviceKey = "backend-only-service-key"
	const reportID = "a47ac10b-58cc-4372-a567-0e02b2c3d479"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/rest/v1/report_review_history" {
			writer.WriteHeader(http.StatusNotFound)
			_, _ = writer.Write([]byte(`{"code":"PGRST205","message":"table missing"}`))
			return
		}
		_, _ = writer.Write([]byte(`{
			"domain":"example.com",
			"report_count":1,
			"verified_report_count":0,
			"unverified_report_count":1,
			"categories":[{"category":"phishing","count":1}],
			"status_counts":[{"status":"pending_review","count":1}],
			"latest_report_at":"2026-12-04T12:00:00Z",
			"reports":[{
				"id":"` + reportID + `",
				"url":"https://example.com",
				"category":"phishing",
				"status":"pending_review",
				"created_at":"2026-12-04T12:00:00Z"
			}],
			"reports_truncated":false
		}`))
	}))
	defer server.Close()

	detail, err := NewReportsRepository(server.URL, serviceKey).
		FindWebsiteCandidate(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("candidate detail failed without history migration: %v", err)
	}
	if detail.ReviewHistoryAvailable || detail.ReviewHistory == nil || len(detail.ReviewHistory) != 0 {
		t.Fatalf("unexpected missing-history response: %#v", detail)
	}

	notFoundServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/rest/v1/rpc/get_investigator_candidate" {
			t.Fatalf("history should not be requested for an absent candidate")
		}
		_, _ = writer.Write([]byte(`null`))
	}))
	defer notFoundServer.Close()
	_, err = NewReportsRepository(notFoundServer.URL, serviceKey).
		FindWebsiteCandidate(context.Background(), "missing.example")
	if !errors.Is(err, investigator.ErrNotFound) {
		t.Fatalf("error = %v, want investigator.ErrNotFound", err)
	}
}

func TestListWebsiteCandidatesRejectsInconsistentPagination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{
			"items":[],
			"pagination":{"page":1,"limit":20,"total":10,"total_pages":2}
		}`))
	}))
	defer server.Close()

	_, err := NewReportsRepository(server.URL, "backend-only-service-key").ListWebsiteCandidates(
		context.Background(),
		investigator.CandidateListFilter{Page: 1, Limit: 20},
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
}
