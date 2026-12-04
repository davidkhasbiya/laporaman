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

func TestListInvestigatorReportsUsesServerFiltersPaginationAndSafeFields(t *testing.T) {
	const serviceKey = "backend-only-service-key"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		query := request.URL.Query()
		if request.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", request.Method)
		}
		if request.Header.Get("apikey") != serviceKey ||
			request.Header.Get("Authorization") != "Bearer "+serviceKey {
			t.Error("investigator query did not use backend service credentials")
		}
		if request.Header.Get("Prefer") != "count=exact" {
			t.Errorf("Prefer = %q, want count=exact", request.Header.Get("Prefer"))
		}
		if query.Get("select") != "id,url,category,status,created_at" {
			t.Errorf("unexpected selected fields: %q", query.Get("select"))
		}
		if strings.Contains(query.Get("select"), "tracking_token_hash") ||
			strings.Contains(query.Get("select"), "user_id") ||
			strings.Contains(query.Get("select"), "description") {
			t.Errorf("list query selected unnecessary fields: %q", query.Get("select"))
		}
		if query.Get("url") != "ilike.*example.com/login*" {
			t.Errorf("search filter = %q", query.Get("url"))
		}
		if query.Get("status") != "eq.under_review" || query.Get("category") != "eq.phishing" {
			t.Errorf("status/category filters are missing: %s", request.URL.RawQuery)
		}
		if query.Get("limit") != "10" || query.Get("offset") != "10" ||
			query.Get("order") != "created_at.desc,id.desc" {
			t.Errorf("pagination/order query is incorrect: %s", request.URL.RawQuery)
		}
		writer.Header().Set("Content-Range", "10-10/11")
		_, _ = writer.Write([]byte(`[{"id":"report-id","url":"https://example.com/login","category":"phishing","status":"under_review","created_at":"2026-12-03T10:00:00Z","tracking_token_hash":"must-not-be-selected"}]`))
	}))
	defer server.Close()

	result, err := NewReportsRepository(server.URL, serviceKey).ListInvestigatorReports(
		context.Background(),
		investigator.ReportListFilter{
			Query: "example.com/login", Status: "under_review", Category: "phishing", Page: 2, Limit: 10,
		},
	)
	if err != nil {
		t.Fatalf("ListInvestigatorReports returned an error: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].ID != "report-id" ||
		result.Pagination.Page != 2 || result.Pagination.Limit != 10 ||
		result.Pagination.Total != 11 || result.Pagination.TotalPages != 2 {
		t.Fatalf("unexpected report page: %#v", result)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("could not encode report page: %v", err)
	}
	for _, field := range []string{"tracking_token_hash", "user_id", "description"} {
		if strings.Contains(string(encoded), field) {
			t.Errorf("report list response exposed %s", field)
		}
	}
}

func TestInvestigatorReportPagesUseStableOrderingAndDoNotOverlap(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		query := request.URL.Query()
		if query.Get("order") != "created_at.desc,id.desc" {
			t.Errorf("page order is not stable: %q", query.Get("order"))
		}
		switch query.Get("offset") {
		case "0":
			writer.Header().Set("Content-Range", "0-1/3")
			_, _ = writer.Write([]byte(`[
				{"id":"id-c","url":"https://c.example","category":"phishing","status":"pending_review","created_at":"2026-12-03T10:00:00Z"},
				{"id":"id-b","url":"https://b.example","category":"phishing","status":"pending_review","created_at":"2026-12-03T10:00:00Z"}
			]`))
		case "2":
			writer.Header().Set("Content-Range", "2-2/3")
			_, _ = writer.Write([]byte(`[
				{"id":"id-a","url":"https://a.example","category":"phishing","status":"pending_review","created_at":"2026-12-03T10:00:00Z"}
			]`))
		default:
			t.Errorf("unexpected offset %q", query.Get("offset"))
			http.Error(writer, "unexpected offset", http.StatusBadRequest)
		}
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, "backend-only-service-key")
	seen := map[string]bool{}
	for page := 1; page <= 2; page++ {
		result, err := repository.ListInvestigatorReports(context.Background(), investigator.ReportListFilter{
			Page:  page,
			Limit: 2,
		})
		if err != nil {
			t.Fatalf("page %d returned an error: %v", page, err)
		}
		for _, report := range result.Items {
			if seen[report.ID] {
				t.Fatalf("report %s appeared on more than one page", report.ID)
			}
			seen[report.ID] = true
		}
	}

	if len(seen) != 3 {
		t.Fatalf("received %d unique reports across pages, want 3", len(seen))
	}
}

func TestUpdateInvestigatorReportReviewUsesServerFunctionAndMapsConflicts(t *testing.T) {
	const serviceKey = "backend-only-service-key"
	const reportID = "a47ac10b-58cc-4372-a567-0e02b2c3d479"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/rest/v1/rpc/update_report_review" {
			t.Errorf("unexpected RPC request: %s %s", request.Method, request.URL.Path)
		}
		if request.Header.Get("apikey") != serviceKey ||
			request.Header.Get("Authorization") != "Bearer "+serviceKey {
			t.Error("review RPC did not use backend service credentials")
		}
		var arguments map[string]string
		if err := json.NewDecoder(request.Body).Decode(&arguments); err != nil {
			t.Fatalf("could not decode review RPC arguments: %v", err)
		}
		if arguments["p_report_id"] != reportID ||
			arguments["p_investigator_id"] != "trusted-investigator" ||
			arguments["p_expected_status"] != "pending_review" ||
			arguments["p_new_status"] != "under_review" ||
			arguments["p_notes"] != "Mulai meninjau laporan ini." {
			t.Errorf("unexpected RPC arguments: %#v", arguments)
		}
		_, _ = writer.Write([]byte(`[{"id":"review-id","report_id":"` + reportID + `","previous_status":"pending_review","status":"under_review","notes":"Mulai meninjau laporan ini.","created_at":"2026-12-03T11:00:00Z","updated_at":"2026-12-03T11:00:00Z"}]`))
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, serviceKey)
	result, err := repository.UpdateInvestigatorReportReview(
		context.Background(),
		reportID,
		"trusted-investigator",
		"pending_review",
		investigator.UpdateReviewRequest{Status: "under_review", Notes: "Mulai meninjau laporan ini."},
	)
	if err != nil {
		t.Fatalf("UpdateInvestigatorReportReview returned an error: %v", err)
	}
	if result.ReportID != reportID || result.PreviousStatus != "pending_review" ||
		result.Status != "under_review" || result.ID != "review-id" {
		t.Fatalf("unexpected review update result: %#v", result)
	}

	conflictServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusBadRequest)
		_, _ = writer.Write([]byte(`{"code":"40001","message":"Report status changed concurrently"}`))
	}))
	defer conflictServer.Close()
	_, err = NewReportsRepository(conflictServer.URL, serviceKey).UpdateInvestigatorReportReview(
		context.Background(),
		reportID,
		"trusted-investigator",
		"pending_review",
		investigator.UpdateReviewRequest{Status: "under_review", Notes: "Mulai meninjau laporan ini."},
	)
	if !errors.Is(err, investigator.ErrConflict) {
		t.Fatalf("conflict error = %v, want ErrConflict", err)
	}
}
