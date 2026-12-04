package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"laporaman/backend/internal/reports"
)

func TestCreateReportInsertsPendingStatusAndOnlyHash(t *testing.T) {
	const serviceKey = "server-only-service-key"
	const tokenHash = "secure-sha256-hash"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/rest/v1/reports" {
			t.Errorf("unexpected request: %s %s", request.Method, request.URL.Path)
		}
		if request.Header.Get("apikey") != serviceKey ||
			request.Header.Get("Authorization") != "Bearer "+serviceKey {
			t.Error("service role headers were not set on the server-side request")
		}
		if request.Header.Get("Prefer") != "return=representation" {
			t.Errorf("Prefer header = %q", request.Header.Get("Prefer"))
		}

		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		var inserted map[string]any
		if err := json.Unmarshal(body, &inserted); err != nil {
			t.Fatal(err)
		}
		if inserted["user_id"] != nil {
			t.Errorf("anonymous user_id = %#v, want null", inserted["user_id"])
		}
		if inserted["tracking_token_hash"] != tokenHash {
			t.Errorf("tracking_token_hash = %#v", inserted["tracking_token_hash"])
		}
		if _, exists := inserted["tracking_token"]; exists {
			t.Error("raw tracking token was included in database insert")
		}
		if inserted["status"] != "pending_review" {
			t.Errorf("status = %#v, want pending_review", inserted["status"])
		}

		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`[{"id":"report-id","url":"https://example.com","category":"phishing","status":"pending_review","created_at":"2026-12-02T10:00:00Z"}]`))
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, serviceKey)
	created, err := repository.CreateReport(context.Background(), reports.Record{
		URL:               "https://example.com",
		NormalizedURL:     "https://example.com",
		Category:          "phishing",
		Description:       "Description with enough information.",
		Status:            "internally_verified",
		TrackingTokenHash: tokenHash,
	})
	if err != nil {
		t.Fatalf("CreateReport returned an error: %v", err)
	}
	if created.ID != "report-id" || created.Status != "pending_review" || created.TrackingToken != "" {
		t.Fatalf("unexpected created report representation: %#v", created)
	}
}

func TestVerifyAccessTokenReadsAuthUserAndTrustedProfileRole(t *testing.T) {
	const userID = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	const serviceKey = "server-only-service-key"
	const accessToken = "user-access-token"
	authChecked := false
	profileChecked := false

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/auth/v1/user":
			authChecked = true
			if request.Header.Get("apikey") != serviceKey {
				t.Error("auth request did not use configured server API key")
			}
			if request.Header.Get("Authorization") != "Bearer "+accessToken {
				t.Error("user access token was not sent to Supabase Auth")
			}
			_, _ = writer.Write([]byte(`{"id":"` + userID + `"}`))
		case "/rest/v1/profiles":
			profileChecked = true
			if request.URL.Query().Get("id") != "eq."+userID ||
				request.URL.Query().Get("select") != "id,role" {
				t.Errorf("unexpected profile query: %s", request.URL.RawQuery)
			}
			if request.Header.Get("Authorization") != "Bearer "+serviceKey {
				t.Error("profile role was not read with trusted backend authorization")
			}
			_, _ = writer.Write([]byte(`[{"id":"` + userID + `","role":"masyarakat"}]`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, serviceKey)
	identity, err := repository.VerifyAccessToken(context.Background(), accessToken)
	if err != nil {
		t.Fatalf("VerifyAccessToken returned an error: %v", err)
	}
	if !authChecked || !profileChecked {
		t.Fatalf("expected both trusted lookups, auth=%t profile=%t", authChecked, profileChecked)
	}
	if identity.UserID != userID || identity.Role != "masyarakat" {
		t.Fatalf("unexpected identity: %#v", identity)
	}
}

func TestVerifyAccessTokenRejectsInvestigatorIdentityOnlyAfterTrustedProfileLookup(t *testing.T) {
	const userID = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/auth/v1/user" {
			_, _ = writer.Write([]byte(`{"id":"` + userID + `"}`))
			return
		}
		_, _ = writer.Write([]byte(`[{"id":"` + userID + `","role":"investigator"}]`))
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, "server-only-service-key")
	identity, err := repository.VerifyAccessToken(context.Background(), "investigator-token")
	if err != nil {
		t.Fatalf("VerifyAccessToken returned an error: %v", err)
	}
	if identity.Role != "investigator" {
		t.Fatalf("role = %q, want investigator", identity.Role)
	}
}

func TestVerifyAccessTokenRejectsInvalidSupabaseSession(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusUnauthorized)
		_, _ = writer.Write([]byte(`{"message":"invalid"}`))
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, "server-only-service-key")
	if _, err := repository.VerifyAccessToken(context.Background(), "expired-token"); err == nil {
		t.Fatal("VerifyAccessToken accepted invalid access token")
	}
}

func TestCreateReportRepositoryDoesNotExposeErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusInternalServerError)
		_, _ = writer.Write([]byte(`{"message":"private database detail"}`))
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, "server-only-service-key")
	_, err := repository.CreateReport(context.Background(), reports.Record{
		URL:               "https://example.com",
		NormalizedURL:     "https://example.com",
		Category:          "other",
		Description:       "Description with enough information.",
		TrackingTokenHash: strings.Repeat("a", 64),
	})
	if err == nil || strings.Contains(err.Error(), "private database detail") {
		t.Fatalf("unexpected repository error: %v", err)
	}
}

func TestFindReportByTrackingHashReturnsOnlyPublicTrackingFields(t *testing.T) {
	const serviceKey = "server-only-service-key"
	tokenHash := "ab" + strings.Repeat("c", 62)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/rest/v1/reports" {
			t.Errorf("unexpected request: %s %s", request.Method, request.URL.Path)
		}
		if request.URL.Query().Get("tracking_token_hash") != "eq."+tokenHash {
			t.Errorf("tracking hash filter = %q", request.URL.Query().Get("tracking_token_hash"))
		}
		if request.URL.Query().Get("select") != "id,url,category,status,created_at,updated_at" {
			t.Errorf("unexpected selected fields: %q", request.URL.Query().Get("select"))
		}
		if request.Header.Get("Authorization") != "Bearer "+serviceKey {
			t.Error("backend service authorization was not used")
		}
		_, _ = writer.Write([]byte(`[{"id":"report-id","url":"https://example.com","category":"phishing","status":"under_review","created_at":"2026-12-02T10:00:00Z","updated_at":"2026-12-02T11:00:00Z"}]`))
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, serviceKey)
	tracked, err := repository.FindReportByTrackingHash(context.Background(), tokenHash)
	if err != nil {
		t.Fatalf("FindReportByTrackingHash returned an error: %v", err)
	}
	if tracked.ID != "report-id" || tracked.Status != "under_review" || tracked.Category != "phishing" {
		t.Fatalf("unexpected tracking result: %#v", tracked)
	}
}

func TestFindReportByTrackingHashReturnsNotFoundWithoutExposingQueryDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`[]`))
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, "server-only-service-key")
	if _, err := repository.FindReportByTrackingHash(context.Background(), strings.Repeat("0", 64)); !errors.Is(err, reports.ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}
