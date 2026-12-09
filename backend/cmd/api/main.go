package main

import (
	"log"
	"os"
	"strconv"
	"strings"

	"laporaman/backend/internal/app"
)

func main() {
	if err := loadBackendEnv(); err != nil {
		log.Fatal(err)
	}

	router := app.NewRouter()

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
