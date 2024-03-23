package main

import (
	"log"
	"os"

	"github.com/goflix/backend/internal/api"
	"github.com/goflix/backend/internal/config"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize API server
	server := api.NewServer(cfg, nil)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := server.Start(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
