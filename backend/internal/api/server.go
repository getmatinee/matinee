package api

import (
	"database/sql"

	"log"

	"strings"

	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/goflix/backend/internal/config"
)

type Server struct {
	router *gin.Engine
	db     *sql.DB
	config *config.Config
}

func NewServer(cfg *config.Config, db *sql.DB) *Server {
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	// Allow multiple origins or use wildcard for development
	if cfg.CORSOrigin == "*" || cfg.CORSOrigin == "" {
		corsConfig.AllowAllOrigins = true
	} else {
		// Support comma-separated origins
		origins := strings.Split(cfg.CORSOrigin, ",")
		for i := range origins {
			origins[i] = strings.TrimSpace(origins[i])
		}
		corsConfig.AllowOrigins = origins
	}
	corsConfig.AllowCredentials = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH", "HEAD"}
	corsConfig.AllowHeaders = []string{
		"Origin",
		"Content-Type",
		"Accept",
		"Authorization",
		"X-Requested-With",
		"Cache-Control",
		"X-CSRF-Token",
	}
	corsConfig.ExposeHeaders = []string{
		"Content-Length",
		"Content-Type",
		"Cache-Control",
		"Retry-After",
	}
	corsConfig.MaxAge = 12 * time.Hour
	router.Use(cors.New(corsConfig))

	server := &Server{
		router: router,
		db:     db,
		config: cfg,
	}

	server.setupRoutes()
	return server
}

func (s *Server) setupRoutes() {
	api := s.router.Group("/api")

	// Health check
	api.GET("/health", s.healthCheck)

	// Authentication routes
	auth := api.Group("/auth")
	{
		auth.GET("/status", s.authStatus)
		auth.POST("/register", s.register)
		auth.POST("/login", s.login)
		auth.POST("/logout", s.requireAuth, s.logout)
	}

	// User profiles
	profiles := api.Group("/profiles")
	{
		profiles.GET("", s.requireAuth, s.listProfiles)
		profiles.POST("", s.requireAuth, s.createProfile)
		profiles.PUT("/:id", s.requireAuth, s.updateProfile)
		profiles.DELETE("/:id", s.requireAuth, s.deleteProfile)
	}

}

func (s *Server) Start(addr string) error {
	return s.router.Run(addr)
}

func (s *Server) logDebug(format string, args ...interface{}) {
	if !s.config.Debug {
		return
	}
	log.Printf("[DEBUG] "+format, args...)
}

func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{"status": "ok"})
}
