package websitecheck

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeRepository struct {
	summary InternalReportSummary
	err     error
	domain  string
}

func (repository *fakeRepository) CheckDomain(_ context.Context, domain string) (InternalReportSummary, error) {
	repository.domain = domain
	return repository.summary, repository.err
}

type fakeProvider struct {
	result SourceResult
}

func (provider fakeProvider) Check(_ context.Context, _ string) SourceResult {
	return provider.result
}

func TestCheckDomainWithNoReportsReturnsNoIndicator(t *testing.T) {
	repository := &fakeRepository{}
	result := NewService(repository,
		NewUnavailableProvider("Google Safe Browsing", "GOOGLE_SAFE_BROWSING_API_KEY"),
		NewUnavailableProvider("VirusTotal", "VIRUSTOTAL_API_KEY"),
	).Check(context.Background(), Target{Domain: "example.com"})

	if repository.domain != "example.com" {
		t.Fatalf("repository received domain %q", repository.domain)
	}
	if result.Status != StatusNoIndicator {
		t.Fatalf("status = %q, want %q", result.Status, StatusNoIndicator)
	}
	if !strings.Contains(strings.Join(result.Reasons, " "), "bukan jaminan") {
		t.Fatalf("no_indicator result lacks safety caveat: %#v", result.Reasons)
	}
	for _, source := range result.Sources[1:] {
		if source.Status != SourceUnavailable {
			t.Fatalf("external source status = %q, want unavailable", source.Status)
		}
	}
}

func TestCheckDomainWithUnverifiedReportsNeedsReview(t *testing.T) {
	result := NewService(&fakeRepository{
		summary: InternalReportSummary{TotalReports: 2, UnverifiedReports: 2},
	}).Check(context.Background(), Target{Domain: "example.com"})

	if result.Status != StatusNeedsReview {
		t.Fatalf("status = %q, want %q", result.Status, StatusNeedsReview)
	}
	if result.Sources[0].RiskDetected {
		t.Fatal("unverified reports must not be marked as confirmed risk")
	}
	if result.Sources[0].InternalReports == nil ||
		result.Sources[0].InternalReports.UnverifiedReports != 2 {
		t.Fatalf("unverified report counts were not retained: %#v", result.Sources[0])
	}
}

func TestCheckDomainWithVerifiedReportIsRisky(t *testing.T) {
	result := NewService(&fakeRepository{
		summary: InternalReportSummary{
			TotalReports:       1,
			VerifiedReports:    1,
			VerifiedCategories: []string{"phishing"},
		},
	}).Check(context.Background(), Target{Domain: "example.com"})

	if result.Status != StatusRisky {
		t.Fatalf("status = %q, want %q", result.Status, StatusRisky)
	}
	if result.Sources[0].InternalReports == nil ||
		len(result.Sources[0].InternalReports.VerifiedCategories) != 1 ||
		result.Sources[0].InternalReports.VerifiedCategories[0] != "phishing" {
		t.Fatalf("verified category was not retained: %#v", result.Sources[0])
	}
}

func TestCheckPreservesConflictingSourceResults(t *testing.T) {
	result := NewService(
		&fakeRepository{
			summary: InternalReportSummary{TotalReports: 1, VerifiedReports: 1},
		},
		fakeProvider{result: SourceResult{
			Name:    "Test reputation source",
			Kind:    "external",
			Status:  SourceChecked,
			Summary: "Tidak ada indikator pada sumber eksternal.",
		}},
	).Check(context.Background(), Target{Domain: "example.com"})

	if result.Status != StatusRisky {
		t.Fatalf("status = %q, want %q", result.Status, StatusRisky)
	}
	if !strings.Contains(strings.Join(result.Reasons, " "), "Hasil sumber berbeda") {
		t.Fatalf("conflicting results were not surfaced: %#v", result.Reasons)
	}
}

func TestCheckWithNoSuccessfulSourcesDoesNotReturnNoIndicator(t *testing.T) {
	result := NewService(
		&fakeRepository{err: errors.New("database unavailable")},
		NewUnavailableProvider("Google Safe Browsing", "GOOGLE_SAFE_BROWSING_API_KEY"),
		NewUnavailableProvider("VirusTotal", "VIRUSTOTAL_API_KEY"),
	).Check(context.Background(), Target{Domain: "example.com"})

	if result.Status != StatusNeedsReview {
		t.Fatalf("status = %q, want %q", result.Status, StatusNeedsReview)
	}
	for _, source := range result.Sources {
		if source.Status != SourceUnavailable {
			t.Fatalf("source %q has status %q, want unavailable", source.Name, source.Status)
		}
	}
}

func TestCheckExternalRiskWithUnavailableInternalDataIsRisky(t *testing.T) {
	result := NewService(
		&fakeRepository{err: errors.New("database unavailable")},
		fakeProvider{result: SourceResult{
			Name:         "Test reputation source",
			Kind:         "external",
			Status:       SourceChecked,
			RiskDetected: true,
			Summary:      "Indikator risiko ditemukan.",
		}},
	).Check(context.Background(), Target{Domain: "example.com"})

	if result.Status != StatusRisky {
		t.Fatalf("status = %q, want %q", result.Status, StatusRisky)
	}
	if len(result.Sources) != 2 || result.Sources[0].Status != SourceUnavailable {
		t.Fatalf("internal source availability was not preserved: %#v", result.Sources)
	}
}

func TestCheckUsesUTCCheckTime(t *testing.T) {
	service := NewService(&fakeRepository{})
	service.now = func() time.Time {
		return time.Date(2026, 12, 2, 10, 0, 0, 0, time.FixedZone("test", 7*60*60))
	}
	result := service.Check(context.Background(), Target{Domain: "example.com"})
	if result.CheckedAt.Location() != time.UTC {
		t.Fatalf("checked_at location = %v, want UTC", result.CheckedAt.Location())
	}
}
