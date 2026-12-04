package supabase

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCheckDomainUsesRestrictedRPCAndServiceAuthorization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/rest/v1/rpc/check_domain_reports" {
			t.Errorf("path = %q", request.URL.Path)
		}
		if request.Method != http.MethodPost {
			t.Errorf("method = %q", request.Method)
		}
		if request.Header.Get("apikey") != "test-service-key" {
			t.Errorf("unexpected apikey header")
		}
		if request.Header.Get("Authorization") != "Bearer test-service-key" {
			t.Errorf("unexpected authorization header")
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		if string(body) != `{"p_domain":"example.com"}` {
			t.Errorf("body = %q", body)
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`[{"total_reports":2,"verified_reports":1,"unverified_reports":1,"verified_categories":["phishing"],"unverified_categories":["other"]}]`))
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, "test-service-key")
	summary, err := repository.CheckDomain(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("CheckDomain returned an error: %v", err)
	}
	if summary.TotalReports != 2 || summary.VerifiedReports != 1 || summary.UnverifiedReports != 1 {
		t.Fatalf("unexpected report summary: %#v", summary)
	}
}

func TestCheckDomainDoesNotRequestWhenCredentialsAreMissing(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = writer.Write([]byte("[]"))
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, "")
	if _, err := repository.CheckDomain(context.Background(), "example.com"); err == nil {
		t.Fatal("CheckDomain succeeded without the service role key")
	}
	if requests.Load() != 0 {
		t.Fatalf("RPC received %d requests without credentials", requests.Load())
	}
}

func TestCheckDomainRejectsMalformedRPCResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`[{"total_reports":4,"verified_reports":1,"unverified_reports":1}]`))
	}))
	defer server.Close()

	repository := NewReportsRepository(server.URL, "test-service-key")
	if _, err := repository.CheckDomain(context.Background(), "example.com"); err == nil {
		t.Fatal("CheckDomain accepted inconsistent counters")
	}
}

func TestCheckDomainMapsReportBucketsAndCategories(t *testing.T) {
	tests := []struct {
		name                 string
		response             string
		total                int
		verified             int
		unverified           int
		verifiedCategories   []string
		unverifiedCategories []string
	}{
		{
			name:                 "no reports",
			response:             `[{"total_reports":0,"verified_reports":0,"unverified_reports":0,"verified_categories":[],"unverified_categories":[]}]`,
			verifiedCategories:   []string{},
			unverifiedCategories: []string{},
		},
		{
			name:       "pending review",
			response:   `[{"total_reports":1,"verified_reports":0,"unverified_reports":1,"verified_categories":[],"unverified_categories":["phishing"]}]`,
			total:      1,
			unverified: 1,
			unverifiedCategories: []string{
				"phishing",
			},
			verifiedCategories: []string{},
		},
		{
			name:                 "internally verified",
			response:             `[{"total_reports":1,"verified_reports":1,"unverified_reports":0,"verified_categories":["digital_fraud"],"unverified_categories":[]}]`,
			total:                1,
			verified:             1,
			verifiedCategories:   []string{"digital_fraud"},
			unverifiedCategories: []string{},
		},
		{
			name:       "mixed report categories",
			response:   `[{"total_reports":3,"verified_reports":1,"unverified_reports":2,"verified_categories":["phishing"],"unverified_categories":["online_gambling","other"]}]`,
			total:      3,
			verified:   1,
			unverified: 2,
			verifiedCategories: []string{
				"phishing",
			},
			unverifiedCategories: []string{
				"online_gambling",
				"other",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				_, _ = writer.Write([]byte(test.response))
			}))
			defer server.Close()

			repository := NewReportsRepository(server.URL, "test-service-key")
			summary, err := repository.CheckDomain(context.Background(), "example.com")
			if err != nil {
				t.Fatalf("CheckDomain returned an error: %v", err)
			}
			if summary.TotalReports != test.total ||
				summary.VerifiedReports != test.verified ||
				summary.UnverifiedReports != test.unverified {
				t.Fatalf("unexpected counts: %#v", summary)
			}
			if !equalStrings(summary.VerifiedCategories, test.verifiedCategories) ||
				!equalStrings(summary.UnverifiedCategories, test.unverifiedCategories) {
				t.Fatalf("unexpected category buckets: %#v", summary)
			}
		})
	}
}

func TestCheckDomainReportsUnavailableForInvalidSupabaseURL(t *testing.T) {
	repository := NewReportsRepository("http://supabase.example", "test-service-key")
	if _, err := repository.CheckDomain(context.Background(), "example.com"); err == nil {
		t.Fatal("CheckDomain succeeded with an invalid Supabase URL")
	}
}

func TestCheckDomainDoesNotFollowRedirectsWithServiceRoleKey(t *testing.T) {
	var redirectedRequests atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		redirectedRequests.Add(1)
		_, _ = writer.Write([]byte("[]"))
	}))
	defer destination.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, destination.URL, http.StatusTemporaryRedirect)
	}))
	defer redirector.Close()

	repository := NewReportsRepository(redirector.URL, "test-service-key")
	if _, err := repository.CheckDomain(context.Background(), "example.com"); err == nil {
		t.Fatal("CheckDomain accepted an RPC redirect")
	}
	if redirectedRequests.Load() != 0 {
		t.Fatalf("followed redirect to a second host %d times", redirectedRequests.Load())
	}
}

func TestRPCURLRequiresHTTPSOutsideLoopback(t *testing.T) {
	if _, err := rpcEndpoint("http://supabase.example"); err == nil {
		t.Fatal("rpcEndpoint accepted remote HTTP")
	}
	endpoint, err := rpcEndpoint("http://127.0.0.1:54321/")
	if err != nil {
		t.Fatalf("rpcEndpoint rejected loopback HTTP: %v", err)
	}
	if !strings.HasSuffix(endpoint, "/rest/v1/rpc/check_domain_reports") {
		t.Fatalf("unexpected endpoint %q", endpoint)
	}
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
