package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"laporaman/backend/internal/reports"
)

var (
	userIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

type reportInsert struct {
	UserID            *string `json:"user_id"`
	URL               string  `json:"url"`
	NormalizedURL     string  `json:"normalized_url"`
	Category          string  `json:"category"`
	Description       string  `json:"description"`
	Status            string  `json:"status"`
	TrackingTokenHash string  `json:"tracking_token_hash"`
}

type reportRepresentation struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Category  string `json:"category"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type authenticatedUser struct {
	ID string `json:"id"`
}

type profileIdentity struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}

func (repository *ReportsRepository) CreateReport(
	ctx context.Context,
	record reports.Record,
) (reports.CreatedReport, error) {
	if repository.baseURL == "" || repository.apiKey == "" {
		return reports.CreatedReport{}, reports.ErrUnavailable
	}

	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/reports")
	if err != nil {
		return reports.CreatedReport{}, reports.ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("select", "id,url,category,status,created_at")
	endpoint.RawQuery = query.Encode()

	body, err := json.Marshal(reportInsert{
		UserID:            record.UserID,
		URL:               record.URL,
		NormalizedURL:     record.NormalizedURL,
		Category:          record.Category,
		Description:       record.Description,
		Status:            "pending_review",
		TrackingTokenHash: record.TrackingTokenHash,
	})
	if err != nil {
		return reports.CreatedReport{}, reports.ErrUnavailable
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return reports.CreatedReport{}, reports.ErrUnavailable
	}
	repository.setServiceHeaders(request)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Prefer", "return=representation")

	response, err := repository.client.Do(request)
	if err != nil {
		return reports.CreatedReport{}, reports.ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return reports.CreatedReport{}, reports.ErrUnavailable
	}

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil || len(responseBody) > maxResponseSize {
		return reports.CreatedReport{}, reports.ErrUnavailable
	}

	var rows []reportRepresentation
	if err := json.Unmarshal(responseBody, &rows); err != nil || len(rows) != 1 {
		return reports.CreatedReport{}, reports.ErrUnavailable
	}
	createdAt, err := time.Parse(time.RFC3339Nano, rows[0].CreatedAt)
	if err != nil || rows[0].ID == "" || rows[0].Status != "pending_review" {
		return reports.CreatedReport{}, reports.ErrUnavailable
	}

	return reports.CreatedReport{
		ID:        rows[0].ID,
		URL:       rows[0].URL,
		Category:  rows[0].Category,
		Status:    rows[0].Status,
		CreatedAt: createdAt,
	}, nil
}

func (repository *ReportsRepository) FindReportByTrackingHash(
	ctx context.Context,
	tokenHash string,
) (reports.TrackedReport, error) {
	if repository.baseURL == "" || repository.apiKey == "" {
		return reports.TrackedReport{}, reports.ErrUnavailable
	}

	endpoint, err := url.Parse(repository.baseURL + "/rest/v1/reports")
	if err != nil {
		return reports.TrackedReport{}, reports.ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("tracking_token_hash", "eq."+tokenHash)
	query.Set("select", "id,url,category,status,created_at,updated_at")
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return reports.TrackedReport{}, reports.ErrUnavailable
	}
	repository.setServiceHeaders(request)

	response, err := repository.client.Do(request)
	if err != nil {
		return reports.TrackedReport{}, reports.ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return reports.TrackedReport{}, reports.ErrUnavailable
	}

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil || len(responseBody) > maxResponseSize {
		return reports.TrackedReport{}, reports.ErrUnavailable
	}

	var rows []struct {
		ID        string `json:"id"`
		URL       string `json:"url"`
		Category  string `json:"category"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}
	if err := json.Unmarshal(responseBody, &rows); err != nil {
		return reports.TrackedReport{}, reports.ErrUnavailable
	}
	if len(rows) == 0 {
		return reports.TrackedReport{}, reports.ErrNotFound
	}
	if len(rows) != 1 {
		return reports.TrackedReport{}, reports.ErrUnavailable
	}

	createdAt, err := time.Parse(time.RFC3339Nano, rows[0].CreatedAt)
	if err != nil {
		return reports.TrackedReport{}, reports.ErrUnavailable
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, rows[0].UpdatedAt)
	if err != nil || rows[0].ID == "" {
		return reports.TrackedReport{}, reports.ErrUnavailable
	}
	return reports.TrackedReport{
		ID:        rows[0].ID,
		URL:       rows[0].URL,
		Category:  rows[0].Category,
		Status:    rows[0].Status,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

func (repository *ReportsRepository) VerifyAccessToken(
	ctx context.Context,
	accessToken string,
) (reports.Identity, error) {
	if repository.baseURL == "" || repository.apiKey == "" {
		return reports.Identity{}, reports.ErrUnavailable
	}
	if strings.TrimSpace(accessToken) == "" {
		return reports.Identity{}, reports.ErrUnauthorized
	}

	userRequest, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		repository.baseURL+"/auth/v1/user",
		nil,
	)
	if err != nil {
		return reports.Identity{}, reports.ErrUnavailable
	}
	repository.setServiceHeaders(userRequest)
	userRequest.Header.Set("Authorization", "Bearer "+accessToken)

	userResponse, err := repository.client.Do(userRequest)
	if err != nil {
		log.Printf("supabase auth user verification request failed: %v", err)
		return reports.Identity{}, reports.ErrUnavailable
	}
	defer userResponse.Body.Close()
	if userResponse.StatusCode == http.StatusUnauthorized || userResponse.StatusCode == http.StatusForbidden {
		return reports.Identity{}, reports.ErrUnauthorized
	}
	if userResponse.StatusCode < http.StatusOK || userResponse.StatusCode >= http.StatusMultipleChoices {
		body, readErr := io.ReadAll(io.LimitReader(userResponse.Body, maxResponseSize+1))
		if readErr != nil {
			log.Printf("supabase auth user verification error response could not be read: %v", readErr)
		} else {
			logSupabaseResponseFailure("auth user verification", userResponse.StatusCode, body)
		}
		return reports.Identity{}, reports.ErrUnavailable
	}
	userBody, err := io.ReadAll(io.LimitReader(userResponse.Body, maxResponseSize+1))
	if err != nil || len(userBody) > maxResponseSize {
		log.Printf("supabase auth user response could not be read")
		return reports.Identity{}, reports.ErrUnavailable
	}

	var user authenticatedUser
	if err := json.Unmarshal(userBody, &user); err != nil || !userIDPattern.MatchString(user.ID) {
		log.Printf("supabase auth user response is invalid")
		return reports.Identity{}, reports.ErrUnauthorized
	}

	profileURL, err := url.Parse(repository.baseURL + "/rest/v1/profiles")
	if err != nil {
		return reports.Identity{}, reports.ErrUnavailable
	}
	profileQuery := profileURL.Query()
	profileQuery.Set("id", "eq."+user.ID)
	profileQuery.Set("select", "id,role")
	profileURL.RawQuery = profileQuery.Encode()

	profileRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, profileURL.String(), nil)
	if err != nil {
		return reports.Identity{}, reports.ErrUnavailable
	}
	repository.setServiceHeaders(profileRequest)

	profileResponse, err := repository.client.Do(profileRequest)
	if err != nil {
		log.Printf("supabase investigator profile lookup failed: %v", err)
		return reports.Identity{}, reports.ErrUnavailable
	}
	defer profileResponse.Body.Close()
	if profileResponse.StatusCode < http.StatusOK || profileResponse.StatusCode >= http.StatusMultipleChoices {
		body, readErr := io.ReadAll(io.LimitReader(profileResponse.Body, maxResponseSize+1))
		if readErr != nil {
			log.Printf("supabase investigator profile error response could not be read: %v", readErr)
		} else {
			logSupabaseResponseFailure("investigator profile lookup", profileResponse.StatusCode, body)
		}
		return reports.Identity{}, reports.ErrUnavailable
	}
	profileBody, err := io.ReadAll(io.LimitReader(profileResponse.Body, maxResponseSize+1))
	if err != nil || len(profileBody) > maxResponseSize {
		log.Printf("supabase investigator profile response could not be read")
		return reports.Identity{}, reports.ErrUnavailable
	}

	var profiles []profileIdentity
	if err := json.Unmarshal(profileBody, &profiles); err != nil || len(profiles) != 1 {
		log.Printf("supabase investigator profile response is invalid")
		return reports.Identity{}, reports.ErrUnauthorized
	}
	if profiles[0].ID != user.ID {
		log.Printf("supabase authenticated user did not match the returned profile")
		return reports.Identity{}, reports.ErrUnauthorized
	}

	return reports.Identity{UserID: user.ID, Role: profiles[0].Role}, nil
}

func (repository *ReportsRepository) setServiceHeaders(request *http.Request) {
	request.Header.Set("apikey", repository.apiKey)
	request.Header.Set("Authorization", "Bearer "+repository.apiKey)
	request.Header.Set("Accept", "application/json")
}
