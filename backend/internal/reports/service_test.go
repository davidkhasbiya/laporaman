package reports

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"
)

type fakeRepository struct {
	record     Record
	calls      int
	err        error
	tracked    TrackedReport
	lookupHash string
	page       ReportPage
	detail     ReportDetail
	listUserID string
	detailUser string
	detailID   string
	filter     ReportListFilter
}

func (repository *fakeRepository) CreateReport(_ context.Context, record Record) (CreatedReport, error) {
	repository.calls++
	repository.record = record
	if repository.err != nil {
		return CreatedReport{}, repository.err
	}
	return CreatedReport{
		ID:        "report-id",
		URL:       record.URL,
		Category:  record.Category,
		Status:    record.Status,
		CreatedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
	}, nil
}

func (repository *fakeRepository) FindReportByTrackingHash(
	_ context.Context,
	hash string,
) (TrackedReport, error) {
	repository.lookupHash = hash
	return repository.tracked, repository.err
}

func (repository *fakeRepository) ListReports(
	_ context.Context,
	userID string,
	filter ReportListFilter,
) (ReportPage, error) {
	repository.listUserID = userID
	repository.filter = filter
	return repository.page, repository.err
}

func (repository *fakeRepository) FindOwnedReport(
	_ context.Context,
	userID string,
	reportID string,
) (ReportDetail, error) {
	repository.detailUser = userID
	repository.detailID = reportID
	return repository.detail, repository.err
}

type fakeIdentityProvider struct {
	identity Identity
	token    string
	err      error
}

func (provider *fakeIdentityProvider) VerifyAccessToken(_ context.Context, token string) (Identity, error) {
	provider.token = token
	return provider.identity, provider.err
}

func validRequest() CreateRequest {
	return CreateRequest{
		URL:         "https://Example.COM./report",
		Category:    "phishing",
		Description: "Website ini meminta password melalui halaman login palsu.",
	}
}

func TestCreateAnonymousReportStoresNullUserAndTokenHash(t *testing.T) {
	repository := &fakeRepository{}
	result, err := NewService(repository, nil).Create(context.Background(), validRequest(), "")
	if err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}
	if repository.calls != 1 || repository.record.UserID != nil {
		t.Fatalf("anonymous user was not stored as NULL: %#v", repository.record.UserID)
	}
	if repository.record.Status != "pending_review" || result.Status != "pending_review" {
		t.Fatalf("report status was not pending_review: record=%q result=%q", repository.record.Status, result.Status)
	}
	if result.TrackingToken == "" || repository.record.TrackingTokenHash == result.TrackingToken {
		t.Fatal("tracking token was not generated separately from its stored hash")
	}
	expectedHash := sha256.Sum256([]byte(result.TrackingToken))
	if repository.record.TrackingTokenHash != hex.EncodeToString(expectedHash[:]) {
		t.Fatal("stored token hash is not the SHA-256 digest of the returned token")
	}
}

func TestCreateAccountReportUsesVerifiedCommunityIdentity(t *testing.T) {
	repository := &fakeRepository{}
	identityProvider := &fakeIdentityProvider{
		identity: Identity{UserID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", Role: "masyarakat"},
	}
	_, err := NewService(repository, identityProvider).Create(
		context.Background(),
		validRequest(),
		"verified-access-token",
	)
	if err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}
	if identityProvider.token != "verified-access-token" {
		t.Fatal("access token was not sent to identity verification")
	}
	if repository.record.UserID == nil || *repository.record.UserID != identityProvider.identity.UserID {
		t.Fatalf("report user ID was not taken from verified identity: %#v", repository.record.UserID)
	}
}

func TestCreateRejectsInvestigatorAccountReport(t *testing.T) {
	repository := &fakeRepository{}
	identityProvider := &fakeIdentityProvider{
		identity: Identity{UserID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", Role: "investigator"},
	}
	_, err := NewService(repository, identityProvider).Create(
		context.Background(),
		validRequest(),
		"verified-access-token",
	)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want ErrForbidden", err)
	}
	if repository.calls != 0 {
		t.Fatalf("repository called %d times for investigator account", repository.calls)
	}
}

func TestCreateRejectsInvalidRequestBeforeDatabaseCall(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CreateRequest)
	}{
		{name: "invalid URL", mutate: func(request *CreateRequest) { request.URL = "http://127.0.0.1" }},
		{name: "missing category", mutate: func(request *CreateRequest) { request.Category = "" }},
		{name: "unknown category", mutate: func(request *CreateRequest) { request.Category = "unsafe" }},
		{name: "blank description", mutate: func(request *CreateRequest) { request.Description = "   \n\t  " }},
		{name: "short description", mutate: func(request *CreateRequest) { request.Description = "terlalu pendek" }},
		{name: "long description", mutate: func(request *CreateRequest) { request.Description = string(make([]rune, MaxDescriptionLength+1)) }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &fakeRepository{}
			request := validRequest()
			test.mutate(&request)
			if _, err := NewService(repository, nil).Create(context.Background(), request, ""); err == nil {
				t.Fatal("Create unexpectedly accepted invalid report")
			}
			if repository.calls != 0 {
				t.Fatalf("repository called %d times for invalid report", repository.calls)
			}
		})
	}
}

func TestCreateDoesNotReturnTrackingTokenWhenInsertFails(t *testing.T) {
	repository := &fakeRepository{err: errors.New("database unavailable")}
	result, err := NewService(repository, nil).Create(context.Background(), validRequest(), "")
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
	if result.TrackingToken != "" {
		t.Fatal("tracking token was returned although report insert failed")
	}
}

func TestTrackLooksUpUsingOnlyTheTokenHash(t *testing.T) {
	repository := &fakeRepository{
		tracked: TrackedReport{ID: "report-id", Status: "pending_review"},
	}
	created, err := NewService(repository, nil).Create(context.Background(), validRequest(), "")
	if err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}
	tracked, err := NewService(repository, nil).Track(context.Background(), created.TrackingToken)
	if err != nil {
		t.Fatalf("Track returned an error: %v", err)
	}
	if repository.lookupHash != repository.record.TrackingTokenHash {
		t.Fatal("Track did not look up the SHA-256 token hash")
	}
	if tracked.ID != "report-id" || tracked.Status != "pending_review" {
		t.Fatalf("unexpected tracked report: %#v", tracked)
	}
}

func TestTrackRejectsMalformedOrUnknownToken(t *testing.T) {
	repository := &fakeRepository{err: ErrNotFound}
	service := NewService(repository, nil)
	if _, err := service.Track(context.Background(), "not-a-token"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("malformed token error = %v, want ErrNotFound", err)
	}
	if repository.lookupHash != "" {
		t.Fatal("malformed token reached the repository")
	}
	if _, err := service.Track(context.Background(), newTokenForTest()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown token error = %v, want ErrNotFound", err)
	}
}

func TestListMineVerifiesMasyarakatAndUsesIdentityUserID(t *testing.T) {
	const userID = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	repository := &fakeRepository{}
	identityProvider := &fakeIdentityProvider{
		identity: Identity{UserID: userID, Role: "masyarakat"},
	}
	page, err := NewService(repository, identityProvider).ListMine(
		context.Background(),
		"verified-token",
		ReportListFilter{Status: "pending_review", Search: "Example.com"},
	)
	if err != nil {
		t.Fatalf("ListMine returned an error: %v", err)
	}
	if repository.listUserID != userID {
		t.Fatalf("repository user ID = %q, want verified ID %q", repository.listUserID, userID)
	}
	if repository.filter.Page != 1 || repository.filter.Limit != 10 ||
		repository.filter.Status != "pending_review" || repository.filter.Search != "example.com" {
		t.Fatalf("unexpected normalized filter: %#v", repository.filter)
	}
	if page.Pagination.Page != 0 {
		t.Fatalf("fake page changed unexpectedly: %#v", page)
	}
}

func TestListMineRejectsNonCommunityRoleAndInvalidFilters(t *testing.T) {
	tests := []struct {
		name   string
		role   string
		filter ReportListFilter
		want   error
	}{
		{name: "investigator", role: "investigator", want: ErrForbidden},
		{name: "unsupported status", role: "masyarakat", filter: ReportListFilter{Status: "unsafe"}, want: ValidationError{}},
		{name: "unsafe search", role: "masyarakat", filter: ReportListFilter{Search: "x.test)or(id.eq.*"}, want: ValidationError{}},
		{name: "invalid page", role: "masyarakat", filter: ReportListFilter{Page: -1}, want: ValidationError{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &fakeRepository{}
			identityProvider := &fakeIdentityProvider{
				identity: Identity{UserID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", Role: test.role},
			}
			_, err := NewService(repository, identityProvider).ListMine(context.Background(), "token", test.filter)
			if test.want == ErrForbidden {
				if !errors.Is(err, ErrForbidden) {
					t.Fatalf("error = %v, want ErrForbidden", err)
				}
			} else {
				var validationError ValidationError
				if !errors.As(err, &validationError) {
					t.Fatalf("error = %v, want ValidationError", err)
				}
			}
			if repository.listUserID != "" {
				t.Fatal("repository was called for a forbidden or invalid request")
			}
		})
	}
}

func TestFindMineRequiresCommunityRoleAndPassesTrustedIdentity(t *testing.T) {
	const userID = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	const reportID = "a47ac10b-58cc-4372-a567-0e02b2c3d479"
	repository := &fakeRepository{}
	identityProvider := &fakeIdentityProvider{
		identity: Identity{UserID: userID, Role: "masyarakat"},
	}
	if _, err := NewService(repository, identityProvider).FindMine(context.Background(), "token", reportID); err != nil {
		t.Fatalf("FindMine returned an error: %v", err)
	}
	if repository.detailUser != userID || repository.detailID != reportID {
		t.Fatalf("repository lookup did not use verified owner and requested report: %#v", repository)
	}
	if _, err := NewService(repository, &fakeIdentityProvider{
		identity: Identity{UserID: userID, Role: "investigator"},
	}).FindMine(context.Background(), "token", reportID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("investigator error = %v, want ErrForbidden", err)
	}
	if _, err := NewService(repository, identityProvider).FindMine(context.Background(), "token", "bad-id"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("invalid ID error = %v, want ErrNotFound", err)
	}
}

func newTokenForTest() string {
	token, err := newTrackingToken()
	if err != nil {
		panic(err)
	}
	return token
}
