package reports

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"laporaman/backend/internal/websitecheck"
)

var (
	ErrUnauthorized = errors.New("report submission requires a valid access token")
	ErrForbidden    = errors.New("only community users may submit account reports")
	ErrUnavailable  = errors.New("report service is unavailable")
	ErrNotFound     = errors.New("report tracking token was not found")
)

var reportIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
var reportSearchPattern = regexp.MustCompile(`^[a-zA-Z0-9.-]{1,253}$`)

const (
	MinDescriptionLength = 20
	MaxDescriptionLength = 2000
	MaxReportPageSize    = 100
)

type CreateRequest struct {
	URL         string `json:"url"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

type Identity struct {
	UserID string
	Role   string
}

type Record struct {
	UserID            *string
	URL               string
	NormalizedURL     string
	Category          string
	Description       string
	Status            string
	TrackingTokenHash string
}

type CreatedReport struct {
	ID            string    `json:"id"`
	URL           string    `json:"url"`
	Category      string    `json:"category"`
	Status        string    `json:"status"`
	TrackingToken string    `json:"tracking_token"`
	CreatedAt     time.Time `json:"created_at"`
}

type TrackedReport struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Category  string    `json:"category"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ReportListFilter struct {
	Page   int
	Limit  int
	Status string
	Search string
}

type ReportPage struct {
	Items      []ReportSummary  `json:"items"`
	Pagination ReportPagination `json:"pagination"`
}

type ReportPagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type ReportSummary struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Category  string    `json:"category"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ReportDetail struct {
	ID          string    `json:"id"`
	URL         string    `json:"url"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Repository interface {
	CreateReport(context.Context, Record) (CreatedReport, error)
	FindReportByTrackingHash(context.Context, string) (TrackedReport, error)
	ListReports(context.Context, string, ReportListFilter) (ReportPage, error)
	FindOwnedReport(context.Context, string, string) (ReportDetail, error)
}

type IdentityProvider interface {
	VerifyAccessToken(context.Context, string) (Identity, error)
}

type ValidationError struct {
	Message string
}

func (err ValidationError) Error() string {
	return err.Message
}

type Service struct {
	repository Repository
	identities IdentityProvider
}

func NewService(repository Repository, identities IdentityProvider) *Service {
	return &Service{repository: repository, identities: identities}
}

func (service *Service) Create(
	ctx context.Context,
	request CreateRequest,
	accessToken string,
) (CreatedReport, error) {
	if service.repository == nil {
		return CreatedReport{}, ErrUnavailable
	}

	target, err := websitecheck.NormalizeTarget(request.URL)
	if err != nil {
		return CreatedReport{}, ValidationError{Message: err.Error()}
	}

	if !validCategory(request.Category) {
		return CreatedReport{}, ValidationError{Message: "Pilih kategori laporan yang tersedia."}
	}

	description := strings.TrimSpace(request.Description)
	descriptionLength := utf8.RuneCountInString(description)
	if descriptionLength < MinDescriptionLength {
		return CreatedReport{}, ValidationError{
			Message: fmt.Sprintf("Deskripsi laporan harus berisi minimal %d karakter.", MinDescriptionLength),
		}
	}
	if descriptionLength > MaxDescriptionLength {
		return CreatedReport{}, ValidationError{
			Message: fmt.Sprintf("Deskripsi laporan maksimal %d karakter.", MaxDescriptionLength),
		}
	}

	var userID *string
	if accessToken != "" {
		if service.identities == nil {
			return CreatedReport{}, ErrUnavailable
		}
		identity, err := service.identities.VerifyAccessToken(ctx, accessToken)
		if err != nil {
			if errors.Is(err, ErrUnauthorized) {
				return CreatedReport{}, ErrUnauthorized
			}
			return CreatedReport{}, ErrUnavailable
		}
		if identity.Role != "masyarakat" {
			return CreatedReport{}, ErrForbidden
		}
		userID = &identity.UserID
	}

	token, err := newTrackingToken()
	if err != nil {
		return CreatedReport{}, ErrUnavailable
	}
	tokenDigest := sha256.Sum256([]byte(token))

	report, err := service.repository.CreateReport(ctx, Record{
		UserID:            userID,
		URL:               target.URL,
		NormalizedURL:     target.URL,
		Category:          request.Category,
		Description:       description,
		Status:            "pending_review",
		TrackingTokenHash: hex.EncodeToString(tokenDigest[:]),
	})
	if err != nil {
		return CreatedReport{}, ErrUnavailable
	}

	report.TrackingToken = token
	return report, nil
}

func (service *Service) Track(ctx context.Context, token string) (TrackedReport, error) {
	if service.repository == nil {
		return TrackedReport{}, ErrUnavailable
	}
	rawToken, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(rawToken) != 32 {
		return TrackedReport{}, ErrNotFound
	}
	digest := sha256.Sum256([]byte(token))
	report, err := service.repository.FindReportByTrackingHash(ctx, hex.EncodeToString(digest[:]))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return TrackedReport{}, ErrNotFound
		}
		return TrackedReport{}, ErrUnavailable
	}
	return report, nil
}

func (service *Service) ListMine(
	ctx context.Context,
	accessToken string,
	filter ReportListFilter,
) (ReportPage, error) {
	if service.repository == nil || service.identities == nil {
		return ReportPage{}, ErrUnavailable
	}
	identity, err := service.communityIdentity(ctx, accessToken)
	if err != nil {
		return ReportPage{}, err
	}
	if err := validateReportListFilter(&filter); err != nil {
		return ReportPage{}, err
	}
	page, err := service.repository.ListReports(ctx, identity.UserID, filter)
	if err != nil {
		return ReportPage{}, ErrUnavailable
	}
	return page, nil
}

func (service *Service) FindMine(
	ctx context.Context,
	accessToken string,
	reportID string,
) (ReportDetail, error) {
	if service.repository == nil || service.identities == nil {
		return ReportDetail{}, ErrUnavailable
	}
	identity, err := service.communityIdentity(ctx, accessToken)
	if err != nil {
		return ReportDetail{}, err
	}
	if !reportIDPattern.MatchString(reportID) {
		return ReportDetail{}, ErrNotFound
	}
	report, err := service.repository.FindOwnedReport(ctx, identity.UserID, reportID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ReportDetail{}, ErrNotFound
		}
		return ReportDetail{}, ErrUnavailable
	}
	return report, nil
}

func (service *Service) communityIdentity(ctx context.Context, accessToken string) (Identity, error) {
	if strings.TrimSpace(accessToken) == "" {
		return Identity{}, ErrUnauthorized
	}
	identity, err := service.identities.VerifyAccessToken(ctx, accessToken)
	if err != nil {
		if errors.Is(err, ErrUnauthorized) {
			return Identity{}, ErrUnauthorized
		}
		return Identity{}, ErrUnavailable
	}
	if identity.Role != "masyarakat" {
		return Identity{}, ErrForbidden
	}
	return identity, nil
}

func validateReportListFilter(filter *ReportListFilter) error {
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.Limit == 0 {
		filter.Limit = 10
	}
	if filter.Page < 1 || filter.Page > 100000 ||
		filter.Limit < 1 || filter.Limit > MaxReportPageSize {
		return ValidationError{Message: "Nomor halaman atau jumlah laporan per halaman tidak valid."}
	}
	if filter.Status != "" && !validReportStatus(filter.Status) {
		return ValidationError{Message: "Filter status laporan tidak valid."}
	}
	filter.Search = strings.TrimSpace(filter.Search)
	if filter.Search != "" {
		if !reportSearchPattern.MatchString(filter.Search) ||
			strings.Contains(filter.Search, "..") ||
			strings.HasPrefix(filter.Search, ".") ||
			strings.HasSuffix(filter.Search, ".") ||
			strings.HasPrefix(filter.Search, "-") ||
			strings.HasSuffix(filter.Search, "-") {
			return ValidationError{Message: "Pencarian hanya menerima nama domain, misalnya example.com."}
		}
		filter.Search = strings.ToLower(filter.Search)
	}
	return nil
}

func validReportStatus(status string) bool {
	switch status {
	case "pending_review", "under_review", "internally_verified",
		"need_more_information", "duplicate", "completed":
		return true
	default:
		return false
	}
}

func validCategory(category string) bool {
	switch category {
	case "online_gambling", "phishing", "digital_fraud", "other":
		return true
	default:
		return false
	}
}

func newTrackingToken() (string, error) {
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}
