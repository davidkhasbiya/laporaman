package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"laporaman/backend/internal/websitecheck"
)

type CheckHandler struct {
	service *websitecheck.Service
}

type checkRequest struct {
	URL string `json:"url"`
}

func NewCheckHandler(service *websitecheck.Service) *CheckHandler {
	return &CheckHandler{service: service}
}

func (handler *CheckHandler) Check(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	var request checkRequest
	if err := decoder.Decode(&request); err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Request pemeriksaan belum valid.")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Kirim satu objek JSON untuk pemeriksaan.")
		return
	}

	target, err := websitecheck.NormalizeTarget(request.URL)
	if err != nil {
		writeError(c, http.StatusBadRequest, "INVALID_URL", err.Error())
		return
	}

	requestContext, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	result := handler.service.Check(requestContext, target)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Pemeriksaan selesai.",
		"data":    result,
	})
}

func writeError(context *gin.Context, status int, code, message string) {
	context.JSON(status, gin.H{
		"success": false,
		"message": message,
		"error": gin.H{
			"code":    code,
			"details": message,
		},
	})
}
