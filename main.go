package main

import (
	"context"
	"embed"
	"html/template"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/thoughtgears/emulator-ui/services"
	"github.com/thoughtgears/emulator-ui/views"
)

//go:embed templates/*
var templateFS embed.FS

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx := context.Background()

	projectID := os.Getenv("PUBSUB_PROJECT_ID")
	if projectID == "" {
		logger.Error("PUBSUB_PROJECT_ID environment variable not set")
		os.Exit(1)
	}

	pubsubService, err := services.NewPubSubService(ctx, projectID)
	if err != nil {
		logger.Error("Failed to create PubSubService", "error", err)
		os.Exit(1)
	}
	defer pubsubService.Close()

	router := gin.Default()
	// Load templates from embedded filesystem
	tmpl, err := template.ParseFS(templateFS, "templates/*.gohtml")
	if err != nil {
		logger.Error("Failed to parse templates", "error", err)
		os.Exit(1)
	}
	router.SetHTMLTemplate(tmpl)

	dashboardView := views.NewDashboardHandler(pubsubService, logger)
	dashboardView.RegisterRoutes(router)

	logger.Info("Starting server on :8080")
	if err := router.Run(":8080"); err != nil {
		logger.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
