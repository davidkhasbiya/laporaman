package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"laporaman/backend/internal/investigator"
)

type InvestigatorDashboardService interface {
	Dashboard(context.Context, string) (investigator.DashboardData, error)
	Report(context.Context, string, string) (investigator.ReportDetail, error)
	ListReports(context.Context, string, investigator.ReportListFilter) (investigator.ReportListData, error)
	UpdateReportReview(context.Context, string, string, investigator.UpdateReviewRequest) (investigator.ReviewUpdate, error)
	ListCandidates(context.Context, string, investigator.CandidateListFilter) (investigator.CandidatePage, error)
	Candidate(context.Context, string, string) (investigator.WebsiteCandidateDetail, error)
	CheckVirusTotal(context.Context, string, string) (investigator.VirusTotalCheckResult, error)
}

type virusTotalCheckRequest struct {
	Domain string `json:"domain"`
}

type InvestigatorDashboardHandler struct {
	service InvestigatorDashboardService
}

func NewInvestigatorDashboardHandler(service InvestigatorDashboardService) *InvestigatorDashboardHandler {
	return &InvestigatorDashboardHandler{service: service}
}

func (handler *InvestigatorDashboardHandler) Get(c *gin.Context) {
	accessToken, err := requiredBearerToken(c.GetHeader("Authorization"))
	if err != nil {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk kembali untuk mengakses fitur Investigator.")
		return
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	result, err := handler.service.Dashboard(requestContext, accessToken)
	writeInvestigatorResult(c, result, err, "Data dashboard Investigator berhasil dimuat.")
}

func (handler *InvestigatorDashboardHandler) GetReport(c *gin.Context) {
	accessToken, err := requiredBearerToken(c.GetHeader("Authorization"))
	if err != nil {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk kembali untuk mengakses fitur Investigator.")
		return
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	result, err := handler.service.Report(requestContext, accessToken, c.Param("id"))
	if errors.Is(err, investigator.ErrUnavailable) {
		log.Printf("investigator report detail failed because an internal dependency is unavailable")
		writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Detail laporan belum dapat dimuat. Silakan coba kembali.")
		return
	}
	writeInvestigatorResult(c, result, err, "Detail laporan berhasil dimuat.")
}

func (handler *InvestigatorDashboardHandler) List(c *gin.Context) {
	accessToken, err := requiredBearerToken(c.GetHeader("Authorization"))
	if err != nil {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk kembali untuk mengakses fitur Investigator.")
		return
	}

	filter := investigator.ReportListFilter{
		Query:    c.Query("q"),
		Status:   c.Query("status"),
		Category: c.Query("category"),
	}
	if page := c.Query("page"); page != "" {
		filter.Page, err = strconv.Atoi(page)
		if err != nil {
			writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Nomor halaman tidak valid.")
			return
		}
	}
	if limit := c.Query("limit"); limit != "" {
		filter.Limit, err = strconv.Atoi(limit)
		if err != nil {
			writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Jumlah laporan per halaman tidak valid.")
			return
		}
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	result, err := handler.service.ListReports(requestContext, accessToken, filter)
	writeInvestigatorResult(c, result, err, "Daftar laporan berhasil dimuat.")
}

func (handler *InvestigatorDashboardHandler) ListCandidates(c *gin.Context) {
	accessToken, err := requiredBearerToken(c.GetHeader("Authorization"))
	if err != nil {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk kembali untuk mengakses fitur Investigator.")
		return
	}

	filter := investigator.CandidateListFilter{
		Query:    c.Query("q"),
		Status:   c.Query("status"),
		Category: c.Query("category"),
	}
	if page := c.Query("page"); page != "" {
		filter.Page, err = strconv.Atoi(page)
		if err != nil {
			writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Nomor halaman tidak valid.")
			return
		}
	}
	if limit := c.Query("limit"); limit != "" {
		filter.Limit, err = strconv.Atoi(limit)
		if err != nil {
			writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Jumlah kandidat per halaman tidak valid.")
			return
		}
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	result, err := handler.service.ListCandidates(requestContext, accessToken, filter)
	if errors.Is(err, investigator.ErrInvalidQuery) {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Filter atau pagination kandidat tidak valid.")
		return
	}
	writeInvestigatorResult(c, result, err, "Daftar kandidat website berhasil dimuat.")
}

func (handler *InvestigatorDashboardHandler) GetCandidate(c *gin.Context) {
	accessToken, err := requiredBearerToken(c.GetHeader("Authorization"))
	if err != nil {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk kembali untuk mengakses fitur Investigator.")
		return
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	result, err := handler.service.Candidate(requestContext, accessToken, c.Param("domain"))
	if errors.Is(err, investigator.ErrNotFound) {
		writeError(c, http.StatusNotFound, "CANDIDATE_NOT_FOUND", "Kandidat website tidak ditemukan.")
		return
	}
	writeInvestigatorResult(c, result, err, "Detail kandidat website berhasil dimuat.")
}

func (handler *InvestigatorDashboardHandler) UpdateReview(c *gin.Context) {
	accessToken, err := requiredBearerToken(c.GetHeader("Authorization"))
	if err != nil {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk kembali untuk mengakses fitur Investigator.")
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8*1024)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	var request investigator.UpdateReviewRequest
	if err := decoder.Decode(&request); err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Data pembaruan status belum valid.")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Kirim satu objek JSON untuk pembaruan status.")
		return
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	result, err := handler.service.UpdateReportReview(requestContext, accessToken, c.Param("id"), request)
	writeInvestigatorResult(c, result, err, "Status laporan berhasil diperbarui.")
}

func (handler *InvestigatorDashboardHandler) CheckVirusTotal(c *gin.Context) {
	accessToken, err := requiredBearerToken(c.GetHeader("Authorization"))
	if err != nil {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk kembali untuk mengakses fitur Investigator.")
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	var request virusTotalCheckRequest
	if err := decoder.Decode(&request); err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Request pemeriksaan domain belum valid.")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Kirim satu objek JSON untuk pemeriksaan domain.")
		return
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	result, err := handler.service.CheckVirusTotal(requestContext, accessToken, request.Domain)
	writeInvestigatorResult(c, result, err, "Pemeriksaan VirusTotal selesai.")
}

func writeInvestigatorResult(c *gin.Context, result any, err error, successMessage string) {
	switch {
	case errors.Is(err, investigator.ErrInvalidReportID):
		writeError(c, http.StatusBadRequest, "INVALID_REPORT_ID", "ID laporan harus berupa UUID yang valid.")
		return
	case errors.Is(err, investigator.ErrInvalidReview):
		writeError(c, http.StatusBadRequest, "INVALID_REVIEW", "Status, transisi, atau catatan peninjauan tidak valid.")
		return
	case errors.Is(err, investigator.ErrInvalidQuery):
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Filter atau pagination laporan tidak valid.")
		return
	case errors.Is(err, investigator.ErrInvalidCandidateDomain):
		writeError(c, http.StatusBadRequest, "INVALID_DOMAIN", "Domain kandidat tidak valid.")
		return
	case errors.Is(err, investigator.ErrConflict):
		writeError(c, http.StatusConflict, "STATUS_CONFLICT", "Status laporan berubah oleh proses lain. Muat ulang detail lalu coba kembali.")
		return
	case errors.Is(err, investigator.ErrUnauthorized):
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi login tidak valid. Silakan masuk kembali.")
		return
	case errors.Is(err, investigator.ErrForbidden):
		writeError(c, http.StatusForbidden, "FORBIDDEN", "Akses hanya tersedia untuk Investigator.")
		return
	case errors.Is(err, investigator.ErrNotFound):
		writeError(c, http.StatusNotFound, "REPORT_NOT_FOUND", "Laporan tidak ditemukan.")
		return
	case errors.Is(err, investigator.ErrVirusTotalNotFound):
		writeError(c, http.StatusNotFound, "VIRUSTOTAL_NOT_FOUND", "Laporan domain tidak ditemukan pada VirusTotal.")
		return
	case errors.Is(err, investigator.ErrVirusTotalRateLimited):
		writeError(c, http.StatusTooManyRequests, "VIRUSTOTAL_RATE_LIMITED", "Batas permintaan VirusTotal tercapai. Silakan coba beberapa saat lagi.")
		return
	case errors.Is(err, investigator.ErrVirusTotalTimeout):
		writeError(c, http.StatusGatewayTimeout, "VIRUSTOTAL_TIMEOUT", "Permintaan ke VirusTotal melebihi batas waktu.")
		return
	case errors.Is(err, investigator.ErrVirusTotalUnavailable):
		writeError(c, http.StatusServiceUnavailable, "VIRUSTOTAL_UNAVAILABLE", "Layanan VirusTotal sedang tidak tersedia.")
		return
	case err != nil:
		writeError(c, http.StatusServiceUnavailable, "DASHBOARD_UNAVAILABLE", "Data dashboard belum dapat dimuat. Silakan coba kembali.")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": successMessage,
		"data":    result,
	})
}
