package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"laporaman/backend/internal/reports"
)

type ReportHandler struct {
	service *reports.Service
}

type trackReportRequest struct {
	TrackingToken string `json:"tracking_token"`
}

func NewReportHandler(service *reports.Service) *ReportHandler {
	return &ReportHandler{service: service}
}

func (handler *ReportHandler) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	var request reports.CreateRequest
	if err := decoder.Decode(&request); err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Data laporan belum valid.")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Kirim satu objek JSON untuk laporan.")
		return
	}

	accessToken, err := optionalBearerToken(c.GetHeader("Authorization"))
	if err != nil {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi login tidak valid. Silakan masuk kembali.")
		return
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	result, err := handler.service.Create(requestContext, request, accessToken)
	if err != nil {
		var validationError reports.ValidationError
		switch {
		case errors.As(err, &validationError):
			writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", validationError.Message)
		case errors.Is(err, reports.ErrUnauthorized):
			writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi login tidak valid. Silakan masuk kembali.")
		case errors.Is(err, reports.ErrForbidden):
			writeError(c, http.StatusForbidden, "FORBIDDEN", "Hanya akun Masyarakat yang dapat mengirim laporan menggunakan akun.")
		default:
			writeError(c, http.StatusServiceUnavailable, "REPORT_CREATE_FAILED", "Laporan belum dapat dikirim. Silakan coba kembali nanti.")
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Laporan berhasil dikirim dan menunggu peninjauan.",
		"data":    result,
	})
}

func (handler *ReportHandler) Track(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	var request trackReportRequest
	if err := decoder.Decode(&request); err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Kode pelacakan belum valid.")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Kirim satu objek JSON untuk pelacakan.")
		return
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	result, err := handler.service.Track(requestContext, strings.TrimSpace(request.TrackingToken))
	if err != nil {
		switch {
		case errors.Is(err, reports.ErrNotFound):
			writeError(c, http.StatusNotFound, "REPORT_NOT_FOUND", "Laporan tidak ditemukan. Periksa kembali kode pelacakan.")
		default:
			writeError(c, http.StatusServiceUnavailable, "TRACKING_UNAVAILABLE", "Layanan pelacakan belum dapat dihubungi. Silakan coba kembali.")
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Status laporan berhasil ditemukan.",
		"data":    result,
	})
}

func (handler *ReportHandler) ListMine(c *gin.Context) {
	accessToken, err := requiredBearerToken(c.GetHeader("Authorization"))
	if err != nil {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk kembali untuk melihat laporan.")
		return
	}

	filter := reports.ReportListFilter{Status: c.Query("status"), Search: c.Query("search")}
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
	result, err := handler.service.ListMine(requestContext, accessToken, filter)
	if err != nil {
		writeReportsError(c, err, "Laporan belum dapat dimuat. Silakan coba kembali nanti.")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Daftar laporan berhasil diambil.",
		"data":    result,
	})
}

func (handler *ReportHandler) GetMine(c *gin.Context) {
	accessToken, err := requiredBearerToken(c.GetHeader("Authorization"))
	if err != nil {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk kembali untuk melihat laporan.")
		return
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	result, err := handler.service.FindMine(requestContext, accessToken, c.Param("id"))
	if err != nil {
		writeReportsError(c, err, "Detail laporan belum dapat dimuat. Silakan coba kembali nanti.")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Detail laporan berhasil diambil.",
		"data":    result,
	})
}

func writeReportsError(c *gin.Context, err error, unavailableMessage string) {
	var validationError reports.ValidationError
	switch {
	case errors.As(err, &validationError):
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", validationError.Message)
	case errors.Is(err, reports.ErrUnauthorized):
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi login tidak valid. Silakan masuk kembali.")
	case errors.Is(err, reports.ErrForbidden):
		writeError(c, http.StatusForbidden, "FORBIDDEN", "Fitur ini hanya tersedia untuk akun Masyarakat.")
	case errors.Is(err, reports.ErrNotFound):
		writeError(c, http.StatusNotFound, "REPORT_NOT_FOUND", "Laporan tidak ditemukan atau tidak dapat diakses.")
	default:
		writeError(c, http.StatusServiceUnavailable, "REPORTS_UNAVAILABLE", unavailableMessage)
	}
}

func optionalBearerToken(header string) (string, error) {
	if strings.TrimSpace(header) == "" {
		return "", nil
	}
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", errors.New("invalid authorization header")
	}
	return parts[1], nil
}

func requiredBearerToken(header string) (string, error) {
	token, err := optionalBearerToken(header)
	if err != nil || token == "" {
		return "", errors.New("missing or invalid authorization header")
	}
	return token, nil
}
