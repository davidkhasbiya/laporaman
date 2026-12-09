package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"laporaman/backend/internal/handler"
	"laporaman/backend/internal/investigator"
	"laporaman/backend/internal/reports"
	"laporaman/backend/internal/repository/supabase"
	"laporaman/backend/internal/virustotal"
	"laporaman/backend/internal/websitecheck"
)

func main() {
	if err := loadBackendEnv(); err != nil {
		log.Fatal(err)
	}

	router := gin.Default()
	router.Use(corsMiddleware())

	router.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "LaporAman backend is running!",
		})
	})

	repository := supabase.NewReportsRepository(
		os.Getenv("SUPABASE_URL"),
		os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
	)
	checkService := websitecheck.NewService(
		repository,
		websitecheck.NewUnavailableProvider(
			"Google Safe Browsing",
			"GOOGLE_SAFE_BROWSING_API_KEY",
		),
		websitecheck.NewUnavailableProvider(
			"VirusTotal",
			"VIRUSTOTAL_API_KEY",
		),
	)
	router.POST("/api/v1/check", handler.NewCheckHandler(checkService).Check)
	reportService := reports.NewService(repository, repository)
	reportHandler := handler.NewReportHandler(reportService)
	router.POST("/api/v1/reports", reportHandler.Create)
	router.POST("/api/v1/reports/track", reportHandler.Track)
	router.GET("/api/v1/reports/me", reportHandler.ListMine)
	router.GET("/api/v1/reports/:id", reportHandler.GetMine)
	vtClient := virustotal.NewClient(os.Getenv("VIRUSTOTAL_API_KEY"))
	investigatorService := investigator.NewService(
		repository,
		repository,
		investigator.WithVirusTotalProvider(vtClient),
	)
	investigatorHandler := handler.NewInvestigatorDashboardHandler(investigatorService)
	router.GET(
		"/api/v1/investigator/dashboard",
		investigatorHandler.Get,
	)
	router.GET("/api/v1/investigator/reports", investigatorHandler.List)
	router.GET("/api/v1/investigator/reports/:id", investigatorHandler.GetReport)
	router.PATCH("/api/v1/investigator/reports/:id/review", investigatorHandler.UpdateReview)
	router.GET("/api/v1/investigator/candidates", investigatorHandler.ListCandidates)
	router.GET("/api/v1/investigator/candidates/:domain", investigatorHandler.GetCandidate)
	router.POST("/api/v1/investigator/virustotal/check", investigatorHandler.CheckVirusTotal)

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	if _, err := strconv.Atoi(port); err != nil {
		panic("PORT must be a numeric port")
	}

	if err := router.Run(":" + port); err != nil {
		panic(err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	allowedOrigins := make(map[string]struct{})
	origins := strings.Split(os.Getenv("FRONTEND_ORIGINS"), ",")
	if strings.TrimSpace(os.Getenv("FRONTEND_ORIGINS")) == "" {
		origins = []string{"http://localhost:3000", "http://127.0.0.1:3000"}
	}
	for _, origin := range origins {
		if trimmed := strings.TrimSpace(origin); trimmed != "" {
			allowedOrigins[trimmed] = struct{}{}
		}
	}

	return func(context *gin.Context) {
		origin := context.GetHeader("Origin")
		if _, ok := allowedOrigins[origin]; ok {
			context.Header("Access-Control-Allow-Origin", origin)
			context.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
			context.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			context.Header("Vary", "Origin")
		}
		if context.Request.Method == http.MethodOptions {
			context.AbortWithStatus(http.StatusNoContent)
			return
		}
		context.Next()
	}
}
