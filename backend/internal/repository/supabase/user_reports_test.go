package supabase

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"laporaman/backend/internal/reports"
)

func TestListReportsFiltersByVerifiedOwnerAndReturnsCount(t *testing.T) {
	const serviceKey = "server-only-service-key"
	const userID = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/rest/v1/reports" {
			t.Errorf("unexpected request: %s %s", request.Method, request.URL.Path)
		}
		query := request.URL.Query()
		if query.Get("user_id") != "eq."+userID {
			t.Errorf("owner filter = %q", query.Get("user_id"))
		}
		if query.Get("status") != "eq.under_review" ||
			query.Get("normalized_url") != "ilike.*example.com*" {
			t.Errorf("missing status or domain filter: %s", request.URL.RawQuery)
		}
		if query.Get("select") != "id,url,category,status,created_at" ||
			query.Get("order") != "created_at.desc" ||
			query.Get("limit") != "5" ||
			query.Get("offset") != "5" {
			t.Errorf("unexpected list query: %s", request.URL.RawQuery)
		}
		if request.Header.Get("Prefer") != "count=exact" {
			t.Errorf("Prefer header = %q", request.Header.Get("Prefer"))
		}
		if request.Header.Get("Authorization") != "Bearer "+serviceKey {
			t.Error("backend service authorization was not used")
		}
		writer.Header().Set("Content-Range", "5-5/11")
		_, _ = writer.Write([]byte(`[{"id":"report-id","url":"https://example.com/login","category":"phishing","status":"under_review","created_at":"2026-12-02T10:00:00Z"}]`))
	}))
	defer server.Close()

	page, err := NewReportsRepository(server.URL, serviceKey).ListReports(
		context.Background(),
		userID,
		reports.ReportListFilter{
			Page: 2, Limit: 5, Status: "under_review", Search: "example.com",
		},
	)
	if err != nil {
		t.Fatalf("ListReports returned an error: %v", err)
	}
	if page.Pagination.Total != 11 || page.Pagination.Page != 2 || page.Pagination.Limit != 5 {
		t.Fatalf("unexpected pagination: %#v", page.Pagination)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "report-id" || page.Items[0].Status != "under_review" {
		t.Fatalf("unexpected report list: %#v", page.Items)
	}
}

func TestFindOwnedReportFiltersByOwnerAndExcludesSensitiveColumns(t *testing.T) {
	const serviceKey = "server-only-service-key"
	const userID = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	const reportID = "a47ac10b-58cc-4372-a567-0e02b2c3d479"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		query := request.URL.Query()
		if query.Get("id") != "eq."+reportID || query.Get("user_id") != "eq."+userID {
			t.Errorf("detail query did not constrain report and owner: %s", request.URL.RawQuery)
		}
		if query.Get("select") != "id,url,category,description,status,created_at,updated_at" {
			t.Errorf("unexpected detail fields: %q", query.Get("select"))
		}
		if query.Get("select") == "" || strings.Contains(query.Get("select"), "tracking_token_hash") {
			t.Error("detail query requested tracking token hash")
		}
		_, _ = writer.Write([]byte(`[{"id":"` + reportID + `","url":"https://example.com","category":"phishing","description":"Submitted report details.","status":"completed","created_at":"2026-12-02T10:00:00Z","updated_at":"2026-12-02T11:00:00Z"}]`))
	}))
	defer server.Close()

	detail, err := NewReportsRepository(server.URL, serviceKey).FindOwnedReport(
		context.Background(), userID, reportID,
	)
	if err != nil {
		t.Fatalf("FindOwnedReport returned an error: %v", err)
	}
	if detail.ID != reportID || detail.Description != "Submitted report details." || detail.Status != "completed" {
		t.Fatalf("unexpected detail: %#v", detail)
	}
}

func TestFindOwnedReportReturnsNotFoundWhenOwnerFilterMatchesNothing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`[]`))
	}))
	defer server.Close()

	_, err := NewReportsRepository(server.URL, "server-only-service-key").FindOwnedReport(
		context.Background(),
		"f47ac10b-58cc-4372-a567-0e02b2c3d479",
		"a47ac10b-58cc-4372-a567-0e02b2c3d479",
	)
	if !errors.Is(err, reports.ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}
