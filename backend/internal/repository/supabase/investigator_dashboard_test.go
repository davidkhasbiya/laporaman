package supabase

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestLoadDashboardCountsReportsAndLoadsRecentAndCandidateRows(t *testing.T) {
	const serviceKey = "server-only-service-key"
	var lock sync.Mutex
	countRequests := map[string]bool{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("apikey") != serviceKey ||
			request.Header.Get("Authorization") != "Bearer "+serviceKey {
			t.Error("dashboard query did not use backend service credentials")
		}
		query := request.URL.Query()
		if request.Method == http.MethodHead {
			status := query.Get("status")
			if status == "" {
				status = "all"
			} else {
				status = strings.TrimPrefix(status, "eq.")
			}
			lock.Lock()
			countRequests[status] = true
			lock.Unlock()
			counts := map[string]string{
				"all":                   "*/11",
				"pending_review":        "*/3",
				"under_review":          "*/2",
				"internally_verified":   "*/1",
				"need_more_information": "*/2",
				"duplicate":             "*/1",
				"completed":             "*/2",
			}
			writer.Header().Set("Content-Range", counts[status])
			return
		}
		if request.Method != http.MethodGet {
			t.Errorf("unexpected method %s", request.Method)
		}
		if query.Get("select") != "id,url,category,status,created_at" {
			t.Errorf("unexpected report columns: %q", query.Get("select"))
		}
		if query.Get("status") == "" {
			if query.Get("limit") != "5" || query.Get("order") != "created_at.desc" {
				t.Errorf("unexpected recent-report query: %s", request.URL.RawQuery)
			}
			_, _ = writer.Write([]byte(`[{"id":"recent-id","url":"https://recent.example","category":"phishing","status":"completed","created_at":"2026-12-03T10:00:00Z"}]`))
			return
		}
		if query.Get("status") != "in.(pending_review,under_review,need_more_information)" ||
			query.Get("limit") != "10" || query.Get("order") != "created_at.asc" {
			t.Errorf("unexpected candidate query: %s", request.URL.RawQuery)
		}
		_, _ = writer.Write([]byte(`[
			{"id":"more-info","url":"https://info.example","category":"phishing","status":"need_more_information","created_at":"2026-11-01T10:00:00Z"},
			{"id":"under-review","url":"https://review.example","category":"phishing","status":"under_review","created_at":"2026-11-02T10:00:00Z"},
			{"id":"pending","url":"https://pending.example","category":"digital_fraud","status":"pending_review","created_at":"2026-12-01T10:00:00Z"}
		]`))
	}))
	defer server.Close()

	data, err := NewReportsRepository(server.URL, serviceKey).LoadDashboard(context.Background())
	if err != nil {
		t.Fatalf("LoadDashboard returned an error: %v", err)
	}
	if data.Stats.TotalReports != 11 ||
		data.Stats.PendingReview != 3 ||
		data.Stats.UnderReview != 2 ||
		data.Stats.CompletedReview != 4 ||
		data.Stats.NeedMoreInformation != 2 {
		t.Fatalf("unexpected status counts: %#v", data.Stats)
	}
	if len(data.RecentReports) != 1 || data.RecentReports[0].ID != "recent-id" {
		t.Fatalf("unexpected recent reports: %#v", data.RecentReports)
	}
	if len(data.Candidates) != 3 ||
		data.Candidates[0].Status != "pending_review" ||
		data.Candidates[1].Status != "under_review" ||
		data.Candidates[2].Status != "need_more_information" {
		t.Fatalf("unexpected candidates: %#v", data.Candidates)
	}
	if len(countRequests) != len(dashboardCountStatuses)+1 {
		t.Fatalf("count requests = %d, want all status buckets and total", len(countRequests))
	}
}

func TestLoadDashboardReturnsUnavailableForMissingCredentials(t *testing.T) {
	repository := NewReportsRepository("http://127.0.0.1:54321", "")
	if _, err := repository.LoadDashboard(context.Background()); err == nil {
		t.Fatal("LoadDashboard succeeded without the service role key")
	}
}

func TestFindInvestigatorReportReturnsOnlyReviewFields(t *testing.T) {
	const serviceKey = "server-only-service-key"
	const reportID = "a47ac10b-58cc-4372-a567-0e02b2c3d479"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		query := request.URL.Query()
		if request.URL.Path == "/rest/v1/report_review_history" {
			if query.Get("report_id") != "eq."+reportID ||
				query.Get("select") != "id,previous_status,new_status,notes,created_at" ||
				strings.Contains(query.Get("select"), "investigator_id") {
				t.Errorf("unexpected review history query: %s", request.URL.RawQuery)
			}
			_, _ = writer.Write([]byte(`[{"id":"review-id","previous_status":"pending_review","new_status":"under_review","notes":"Mulai meninjau laporan ini.","created_at":"2026-12-03T11:00:00Z","investigator_id":"private-id"}]`))
			return
		}
		if query.Get("id") != "eq."+reportID {
			t.Errorf("report ID filter = %q", query.Get("id"))
		}
		if query.Get("select") != "id,url,category,description,status,created_at,updated_at" ||
			strings.Contains(query.Get("select"), "tracking_token_hash") ||
			strings.Contains(query.Get("select"), "user_id") {
			t.Errorf("unexpected detail fields: %q", query.Get("select"))
		}
		_, _ = writer.Write([]byte(`[{"id":"` + reportID + `","url":"https://example.com","category":"phishing","description":"Submitted report details.","status":"under_review","created_at":"2026-12-01T10:00:00Z","updated_at":"2026-12-02T10:00:00Z"}]`))
	}))
	defer server.Close()

	detail, err := NewReportsRepository(server.URL, serviceKey).FindInvestigatorReport(context.Background(), reportID)
	if err != nil {
		t.Fatalf("FindInvestigatorReport returned an error: %v", err)
	}
	if detail.ID != reportID || detail.Description != "Submitted report details." ||
		detail.Status != "under_review" || len(detail.ReviewHistory) != 1 ||
		detail.ReviewHistory[0].Notes != "Mulai meninjau laporan ini." ||
		!detail.ReviewHistoryAvailable {
		t.Fatalf("unexpected report detail: %#v", detail)
	}
}

func TestFindInvestigatorReportAllowsMissingReviewHistoryMigration(t *testing.T) {
	const serviceKey = "server-only-service-key"
	const reportID = "a47ac10b-58cc-4372-a567-0e02b2c3d479"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/rest/v1/report_review_history" {
			writer.WriteHeader(http.StatusNotFound)
			_, _ = writer.Write([]byte(`{"code":"PGRST205","message":"Could not find the table in the schema cache"}`))
			return
		}
		_, _ = writer.Write([]byte(`[{"id":"` + reportID + `","url":"https://example.com","category":"phishing","description":null,"status":"pending_review","created_at":"2026-12-01T10:00:00Z","updated_at":"2026-12-01T10:00:00Z"}]`))
	}))
	defer server.Close()

	detail, err := NewReportsRepository(server.URL, serviceKey).FindInvestigatorReport(context.Background(), reportID)
	if err != nil {
		t.Fatalf("FindInvestigatorReport failed when review history migration is missing: %v", err)
	}
	if detail.ID != reportID || detail.Description != "" || detail.ReviewHistoryAvailable ||
		detail.ReviewHistory == nil || len(detail.ReviewHistory) != 0 {
		t.Fatalf("unexpected detail without review history migration: %#v", detail)
	}
}

func TestFindInvestigatorReportKeepsEmptyHistoryDistinctFromMissingMigration(t *testing.T) {
	const serviceKey = "server-only-service-key"
	const reportID = "a47ac10b-58cc-4372-a567-0e02b2c3d479"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/rest/v1/report_review_history" {
			_, _ = writer.Write([]byte(`[]`))
			return
		}
		_, _ = writer.Write([]byte(`[{"id":"` + reportID + `","url":"https://example.com","category":"phishing","description":"No history yet.","status":"pending_review","created_at":"2026-12-01T10:00:00Z","updated_at":"2026-12-01T10:00:00Z"}]`))
	}))
	defer server.Close()

	detail, err := NewReportsRepository(server.URL, serviceKey).FindInvestigatorReport(context.Background(), reportID)
	if err != nil {
		t.Fatalf("FindInvestigatorReport returned an error: %v", err)
	}
	if !detail.ReviewHistoryAvailable || detail.ReviewHistory == nil || len(detail.ReviewHistory) != 0 {
		t.Fatalf("empty but available history was misclassified: %#v", detail)
	}
}

func TestFindInvestigatorReportReturnsUnavailableForSupabaseFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusInternalServerError)
		_, _ = writer.Write([]byte(`{"code":"XX000","message":"database failure"}`))
	}))
	defer server.Close()

	_, err := NewReportsRepository(server.URL, "server-only-service-key").
		FindInvestigatorReport(context.Background(), "a47ac10b-58cc-4372-a567-0e02b2c3d479")
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
}
