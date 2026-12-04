package websitecheck

import (
	"context"
	"fmt"
	"time"
)

type Service struct {
	repository InternalRepository
	providers  []ReputationProvider
	now        func() time.Time
}

func NewService(repository InternalRepository, providers ...ReputationProvider) *Service {
	return &Service{
		repository: repository,
		providers:  providers,
		now:        time.Now,
	}
}

func (service *Service) Check(ctx context.Context, target Target) CheckResult {
	checkedAt := service.now().UTC()
	sources := make([]SourceResult, 0, len(service.providers)+1)
	var internalSummary *InternalReportSummary

	if service.repository == nil {
		sources = append(sources, SourceResult{
			Name:    "Data internal LaporAman",
			Kind:    "internal",
			Status:  SourceUnavailable,
			Summary: "Data laporan internal belum dapat diakses.",
		})
	} else if summary, err := service.repository.CheckDomain(ctx, target.Domain); err != nil {
		sources = append(sources, SourceResult{
			Name:    "Data internal LaporAman",
			Kind:    "internal",
			Status:  SourceUnavailable,
			Summary: "Data laporan internal belum dapat diakses.",
		})
	} else {
		internalSummary = &summary
		source := SourceResult{
			Name:            "Data internal LaporAman",
			Kind:            "internal",
			Status:          SourceChecked,
			CheckedAt:       timePointer(checkedAt),
			InternalReports: internalSummary,
		}
		switch {
		case summary.VerifiedReports > 0:
			source.RiskDetected = true
			source.Summary = fmt.Sprintf(
				"Ada %d laporan yang telah diverifikasi investigator.",
				summary.VerifiedReports,
			)
		case summary.UnverifiedReports > 0:
			source.Summary = fmt.Sprintf(
				"Ada %d laporan yang belum diverifikasi investigator.",
				summary.UnverifiedReports,
			)
		default:
			source.Summary = "Tidak ditemukan laporan internal untuk domain ini."
		}
		sources = append(sources, source)
	}

	for _, provider := range service.providers {
		sources = append(sources, provider.Check(ctx, target.Domain))
	}

	return aggregate(target.Domain, checkedAt, sources, internalSummary)
}

func aggregate(
	domain string,
	checkedAt time.Time,
	sources []SourceResult,
	internalSummary *InternalReportSummary,
) CheckResult {
	reasons := make([]string, 0, 4)
	successfulSources := make([]SourceResult, 0, len(sources))
	riskSources := make([]SourceResult, 0, len(sources))
	noRiskSources := make([]SourceResult, 0, len(sources))

	for _, source := range sources {
		if source.Status != SourceChecked {
			continue
		}
		successfulSources = append(successfulSources, source)
		if source.RiskDetected {
			riskSources = append(riskSources, source)
		} else {
			noRiskSources = append(noRiskSources, source)
		}
	}

	if len(riskSources) > 0 {
		for _, source := range riskSources {
			if source.Summary != "" {
				reasons = append(reasons, source.Summary)
			}
			for _, indicator := range source.Indicators {
				reasons = append(reasons, indicator)
			}
		}
	} else if internalSummary != nil && internalSummary.UnverifiedReports > 0 {
		reasons = append(reasons, fmt.Sprintf(
			"Ada %d laporan internal yang belum diverifikasi; informasi ini belum mengonfirmasi adanya risiko.",
			internalSummary.UnverifiedReports,
		))
	}

	if len(riskSources) > 0 && len(noRiskSources) > 0 {
		reasons = append(reasons, fmt.Sprintf(
			"Hasil sumber berbeda: %s menemukan indikator, sementara %s tidak menemukannya.",
			sourceNames(riskSources),
			sourceNames(noRiskSources),
		))
	}

	status := StatusNeedsReview
	switch {
	case len(riskSources) > 0:
		status = StatusRisky
	case internalSummary != nil && internalSummary.UnverifiedReports > 0:
		status = StatusNeedsReview
	case len(successfulSources) == 0:
		reasons = append(reasons, "Tidak ada sumber pemeriksaan yang berhasil diakses.")
	case len(successfulSources) > 0:
		status = StatusNoIndicator
		reasons = append(reasons,
			"Tidak ditemukan indikator pada sumber yang berhasil diperiksa.",
			"Hasil ini bukan jaminan bahwa website aman.",
		)
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "Informasi yang tersedia belum cukup untuk menyimpulkan hasil pemeriksaan.")
	}

	return CheckResult{
		Domain:    domain,
		Status:    status,
		Reasons:   reasons,
		CheckedAt: checkedAt,
		Sources:   sources,
	}
}

func sourceNames(sources []SourceResult) string {
	names := make([]string, 0, len(sources))
	for _, source := range sources {
		names = append(names, source.Name)
	}
	return joinNames(names)
}

func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return "Tidak ada sumber"
	case 1:
		return names[0]
	case 2:
		return names[0] + " dan " + names[1]
	default:
		result := names[0]
		for _, name := range names[1 : len(names)-1] {
			result += ", " + name
		}
		return result + ", dan " + names[len(names)-1]
	}
}

func timePointer(value time.Time) *time.Time {
	return &value
}
