package api

import (
	"context"
	"database/sql"

	"log"

	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/goflix/backend/internal/config"
	"github.com/goflix/backend/internal/hls"

	"github.com/google/uuid"
)

type Server struct {
	router      *gin.Engine
	db          *sql.DB
	config      *config.Config
	hlsSessions sync.Map // map[string]*hlsSession
	hlsService  *hls.Service
}

type hlsSession struct {
	SessionID    string
	FileID       uuid.UUID
	Token        string
	OutputDir    string
	Cancel       context.CancelFunc
	FFmpegCmd    *exec.Cmd
	StartTime    float64
	CreatedAt    time.Time
	LastAccessed time.Time
	CleanupTimer *time.Timer
	Variants     []hls.VariantConfig
	AudioTracks  []hls.AudioTrackConfig
	State        string // "transcoding", "ready", "failed"
	mu           sync.RWMutex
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

	// Ensure HLS cache directory exists
	if err := os.MkdirAll(cfg.HLSCachePath, 0755); err != nil {
		log.Printf("Warning: Failed to create HLS cache directory: %v", err)
	}

	server.setupRoutes()
	server.InitializeHLSService()
	return server
}

func (s *Server) setupRoutes() {
	api := s.router.Group("/api")

	// New HLS endpoints
	api.GET("/media-files/:id/hls", s.requireAuth, s.getHLSStreamURL)

	// Legacy streaming endpoints (kept for backward compatibility)
	api.POST("/stream/sessions", s.requireAuth, s.createStreamSession)
	api.GET("/stream/play", s.playStream)
	// HLS endpoint - token in query parameter (handles stats and cleanup via resource path)
	api.GET("/stream/hls/:sessionId/*resource", s.serveHLSResource)
	api.DELETE("/stream/hls/:sessionId", s.requireAuth, s.cleanupHLSSessionHandler)
	// HLS serving endpoints (public, but can add auth if needed)
	hlsGroup := s.router.Group("/hls")
	{
		hlsGroup.GET("/:asset_id/master.m3u8", s.serveHLSMaster)
		hlsGroup.GET("/:asset_id/:variant/index.m3u8", s.serveHLSVariant)
		hlsGroup.GET("/:asset_id/:variant/:segment", s.serveHLSSegment)
	}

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
