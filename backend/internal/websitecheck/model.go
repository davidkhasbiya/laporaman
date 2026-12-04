package websitecheck

import (
	"context"
	"time"
)

type CheckStatus string

const (
	StatusRisky       CheckStatus = "risky"
	StatusNeedsReview CheckStatus = "needs_review"
	StatusNoIndicator CheckStatus = "no_indicator"
)

type SourceStatus string

const (
	SourceChecked     SourceStatus = "checked"
	SourceUnavailable SourceStatus = "unavailable"
)

type InternalReportSummary struct {
	TotalReports         int      `json:"total_reports"`
	VerifiedReports      int      `json:"verified_reports"`
	UnverifiedReports    int      `json:"unverified_reports"`
	VerifiedCategories   []string `json:"verified_categories"`
	UnverifiedCategories []string `json:"unverified_categories"`
}

type SourceResult struct {
	Name            string                 `json:"name"`
	Kind            string                 `json:"kind"`
	Status          SourceStatus           `json:"status"`
	Summary         string                 `json:"summary"`
	CheckedAt       *time.Time             `json:"checked_at,omitempty"`
	RiskDetected    bool                   `json:"risk_detected,omitempty"`
	Indicators      []string               `json:"indicators,omitempty"`
	InternalReports *InternalReportSummary `json:"internal_reports,omitempty"`
}

type CheckResult struct {
	Domain    string         `json:"domain"`
	Status    CheckStatus    `json:"status"`
	Reasons   []string       `json:"reasons"`
	CheckedAt time.Time      `json:"checked_at"`
	Sources   []SourceResult `json:"sources"`
}

type InternalRepository interface {
	CheckDomain(ctx context.Context, domain string) (InternalReportSummary, error)
}

type ReputationProvider interface {
	Check(ctx context.Context, domain string) SourceResult
}
