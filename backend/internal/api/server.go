package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/goflix/backend/internal/config"
	"github.com/goflix/backend/internal/hls"
	"github.com/goflix/backend/internal/metadata"
	"github.com/goflix/backend/internal/models"
	"github.com/google/uuid"
)

type Server struct {
	router           *gin.Engine
	db               *sql.DB
	config           *config.Config
	jobs             *jobRunner
	metadataMu       sync.RWMutex
	metadataSettings models.MetadataSettings
	hlsSessions      sync.Map // map[string]*hlsSession
	hlsService       *hls.Service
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

	router := gin.Default()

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
	server.jobs = newJobRunner(server)
	server.jobs.start()
	server.loadMetadataSettings()
	return server
}

func (s *Server) setupRoutes() {
	api := s.router.Group("/api")

	api.GET("/assets", s.serveAsset)
	api.GET("/jobs", s.requireAdmin, s.listAllJobs)

	// New HLS endpoints
	api.GET("/media-files/:id/hls", s.requireAuth, s.getHLSStreamURL)

	// Legacy streaming endpoints (kept for backward compatibility)
	api.POST("/stream/sessions", s.requireAuth, s.createStreamSession)
	api.GET("/stream/play", s.playStream)
	// HLS endpoint - token in query parameter (handles stats and cleanup via resource path)
	api.GET("/stream/hls/:sessionId/*resource", s.serveHLSResource)
	api.DELETE("/stream/hls/:sessionId", s.requireAuth, s.cleanupHLSSessionHandler)
	settings := api.Group("/settings", s.requireAdmin)
	{
		settings.GET("/metadata", s.getMetadataSettingsHandler)
		settings.PUT("/metadata", s.updateMetadataSettingsHandler)
		settings.POST("/metadata/test/tmdb", s.testTMDBAPIKey)
		settings.POST("/metadata/test/tvdb", s.testTVDBAPIKey)
	}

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

	// Media routes
	media := api.Group("/media")
	{
		media.GET("", s.listMedia)
		media.GET("/:id", s.getMedia)
		media.GET("/:id/stream", s.streamMedia)
		media.POST("", s.requireAuth, s.createMedia)
		media.PUT("/:id", s.requireAuth, s.updateMedia)
		media.DELETE("/:id", s.requireAuth, s.deleteMedia)
	}

	// TV Series routes
	tv := api.Group("/tv")
	{
		tv.GET("", s.listTVSeries)
		tv.GET("/:id", s.getTVSeries)
		tv.GET("/:id/seasons", s.getTVSeasons)
		tv.GET("/:id/seasons/:seasonNumber/episodes", s.getTVEpisodes)
		tv.GET("/:id/episodes/:episodeId/stream", s.streamEpisode)
		tv.GET("/episodes/:episodeId/stream", s.streamEpisode)
	}

	// Movies routes
	movies := api.Group("/movies")
	{
		movies.GET("", s.listMovies)
		movies.GET("/:id", s.getMovie)
	}

	// Documentaries routes
	documentaries := api.Group("/documentaries")
	{
		documentaries.GET("", s.listDocumentaries)
		documentaries.GET("/:id", s.getDocumentary)
	}

	// Search
	api.GET("/search", s.searchMedia)

	// User profiles
	profiles := api.Group("/profiles")
	{
		profiles.GET("", s.requireAuth, s.listProfiles)
		profiles.POST("", s.requireAuth, s.createProfile)
		profiles.PUT("/:id", s.requireAuth, s.updateProfile)
		profiles.DELETE("/:id", s.requireAuth, s.deleteProfile)
	}

	// Watch history
	history := api.Group("/history")
	{
		history.GET("", s.requireAuth, s.getWatchHistory)
		history.POST("", s.requireAuth, s.updateWatchHistory)
		history.GET("/continue", s.requireAuth, s.getContinueWatching)
	}

	// Watchlist
	watchlist := api.Group("/watchlist")
	{
		watchlist.GET("", s.requireAuth, s.getWatchlist)
		watchlist.POST("", s.requireAuth, s.addToWatchlist)
		watchlist.DELETE("/:id", s.requireAuth, s.removeFromWatchlist)
	}

	// Tags
	tags := api.Group("/tags")
	{
		tags.GET("", s.listTags)
		tags.POST("", s.requireAuth, s.createTag)
		tags.PUT("/:id", s.requireAuth, s.updateTag)
		tags.DELETE("/:id", s.requireAuth, s.deleteTag)
	}

	// Genres
	genres := api.Group("/genres")
	{
		genres.GET("", s.listGenres)
	}

	// Libraries (admin)
	libraries := api.Group("/libraries")
	{
		libraries.GET("", s.requireAuth, s.listLibraries)
		libraries.GET("/:id", s.requireAuth, s.getLibrary)
		libraries.POST("", s.requireAdmin, s.createLibrary)
		libraries.PATCH("/:id", s.requireAdmin, s.updateLibrary)
		libraries.DELETE("/:id", s.requireAdmin, s.deleteLibrary)
		libraries.PUT("/:id/paths", s.requireAdmin, s.updateLibraryPaths)
		libraries.POST("/:id/scan", s.requireAdmin, s.enqueueLibraryScan)
		libraries.POST("/:id/refresh-metadata", s.requireAdmin, s.refreshLibraryMetadata)
		libraries.GET("/:id/jobs", s.requireAdmin, s.listLibraryJobs)
		libraries.GET("/:id/jobs/:jobId", s.requireAdmin, s.getLibraryJob)
		libraries.GET("/:id/recent", s.requireAuth, s.getLibraryRecentMedia)
		libraries.GET("/browse", s.requireAuth, s.browseMediaPaths)
	}

	// Ratings
	ratings := api.Group("/ratings")
	{
		ratings.POST("", s.requireAuth, s.createRating)
		ratings.PUT("/:id", s.requireAuth, s.updateRating)
		ratings.DELETE("/:id", s.requireAuth, s.deleteRating)
	}

	// Playback state
	playback := api.Group("/playback", s.requireAuth)
	{
		playback.GET("/state/:media_file_id", s.getPlaybackState)
		playback.PUT("/state", s.updatePlaybackState)
		playback.GET("/recent", s.getRecentPlayback)
		playback.GET("/media/:id", s.getMediaPlaybackState)
	}

	// Media file tracks
	api.GET("/media-files/:id/tracks", s.requireAuth, s.getMediaFileTracks)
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

func (s *Server) getMetadataSettingsHandler(c *gin.Context) {
	settings := s.currentMetadataSettings()
	sanitized := settings
	sanitized.Providers.TMDBAPIKey = maskSecret(sanitized.Providers.TMDBAPIKey)
	sanitized.Providers.TVDBAPIKey = maskSecret(sanitized.Providers.TVDBAPIKey)
	sanitized.Providers.TVDBPin = maskSecret(sanitized.Providers.TVDBPin)
	sanitized.Providers.IMDbAPIKey = maskSecret(sanitized.Providers.IMDbAPIKey)
	c.JSON(http.StatusOK, sanitized)
}

func (s *Server) updateMetadataSettingsHandler(c *gin.Context) {
	var payload models.MetadataSettings
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(payload.ProviderPriority) == 0 {
		payload.ProviderPriority = []string{"local", "tmdb", "tvdb"}
	}
	if payload.StoreMode == "" {
		payload.StoreMode = "local"
	}
	if payload.RatingProvider == "" {
		payload.RatingProvider = "imdb"
	}

	if err := s.persistMetadataSettings(payload); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to persist metadata settings"})
		return
	}
	s.metadataMu.Lock()
	s.metadataSettings = payload
	s.metadataMu.Unlock()

	c.JSON(http.StatusOK, gin.H{"message": "Metadata settings updated"})
}

func (s *Server) loadMetadataSettings() {
	settings, err := s.fetchMetadataSettingsFromDB()
	if err != nil {
		s.logDebug("metadata settings load failed: %v", err)
		settings = defaultMetadataSettings()
	}
	s.metadataMu.Lock()
	s.metadataSettings = settings
	s.metadataMu.Unlock()
}

func (s *Server) fetchMetadataSettingsFromDB() (models.MetadataSettings, error) {
	var value []byte
	err := s.db.QueryRow(`SELECT value FROM app_settings WHERE key = 'metadata'`).Scan(&value)
	if err == sql.ErrNoRows {
		return defaultMetadataSettings(), nil
	}
	if err != nil {
		return models.MetadataSettings{}, err
	}
	var settings models.MetadataSettings
	if err := json.Unmarshal(value, &settings); err != nil {
		return models.MetadataSettings{}, err
	}
	return settings, nil
}

func (s *Server) persistMetadataSettings(settings models.MetadataSettings) error {
	payload, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`
		INSERT INTO app_settings (key, value, updated_at)
		VALUES ('metadata', $1, CURRENT_TIMESTAMP)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = CURRENT_TIMESTAMP
	`, payload)
	return err
}

func (s *Server) currentMetadataSettings() models.MetadataSettings {
	s.metadataMu.RLock()
	defer s.metadataMu.RUnlock()
	return s.metadataSettings
}

func defaultMetadataSettings() models.MetadataSettings {
	return models.MetadataSettings{
		ProviderPriority: []string{"local", "tmdb", "tvdb"},
		StoreMode:        "local",
		CachePath:        "",
		PreferLocal:      true,
		WriteNFO:         true,
		WriteImages:      true,
		SaveToLibrary:    true,
		RatingProvider:   "imdb",
		Providers:        models.MetadataProviderKeys{},
	}
}

func mergeMetadataSettings(base models.MetadataSettings, override *models.MetadataLibrarySettings) models.MetadataSettings {
	if override == nil {
		return base
	}
	result := base
	if len(override.ProviderPriority) > 0 {
		result.ProviderPriority = override.ProviderPriority
	}
	if override.StoreMode != "" {
		result.StoreMode = override.StoreMode
	}
	if override.CachePath != "" {
		result.CachePath = override.CachePath
	}
	if override.PreferLocal != nil {
		result.PreferLocal = *override.PreferLocal
	}
	if override.WriteNFO != nil {
		result.WriteNFO = *override.WriteNFO
	}
	if override.WriteImages != nil {
		result.WriteImages = *override.WriteImages
	}
	if override.SaveToLibrary != nil {
		result.SaveToLibrary = *override.SaveToLibrary
	}
	return result
}

func maskSecret(value string) string {
	if value == "" {
		return ""
	}
	if len(value) <= 4 {
		return "****"
	}
	return value[:2] + strings.Repeat("*", len(value)-4) + value[len(value)-2:]
}

// testTMDBAPIKey tests a TMDB API key by making a simple search request
func (s *Server) testTMDBAPIKey(c *gin.Context) {
	var payload struct {
		APIKey string `json:"api_key" binding:"required"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "API key required"})
		return
	}

	// Validate API key is not empty
	if payload.APIKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "API key cannot be empty"})
		return
	}

	// Test the API key by searching for a well-known movie
	tmdb := metadata.NewTMDBProvider(payload.APIKey)
	results, err := tmdb.SearchMovie("The Matrix", nil)
	if err != nil {
		// Check if it's an authentication error (401)
		errMsg := err.Error()
		if strings.Contains(errMsg, "401") {
			c.JSON(http.StatusOK, gin.H{
				"valid": false,
				"error": "Invalid API key. Please check your TMDB API key.",
			})
			return
		}
		// For other errors, return as invalid but with the error message
		c.JSON(http.StatusOK, gin.H{
			"valid": false,
			"error": errMsg,
		})
		return
	}

	if len(results) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"valid": false,
			"error": "API key works but no results returned",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":   true,
		"message": fmt.Sprintf("API key is valid. Found %d results for test search.", len(results)),
	})
}

// testTVDBAPIKey tests a TVDB API key (PIN is optional) by attempting to authenticate
func (s *Server) testTVDBAPIKey(c *gin.Context) {
	var payload struct {
		APIKey string `json:"api_key" binding:"required"`
		Pin    string `json:"pin,omitempty"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "API key required"})
		return
	}

	// Test the API key by creating a provider and attempting authentication
	tvdb := metadata.NewTVDBProvider(payload.APIKey, payload.Pin)
	results, err := tvdb.SearchTV("Breaking Bad", nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid": false,
			"error": err.Error(),
		})
		return
	}

	if len(results) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"valid": false,
			"error": "API key works but no results returned",
		})
		return
	}

	pinMsg := ""
	if payload.Pin != "" {
		pinMsg = " and PIN are"
	} else {
		pinMsg = " is"
	}
	c.JSON(http.StatusOK, gin.H{
		"valid":   true,
		"message": fmt.Sprintf("API key%s valid. Found %d results for test search.", pinMsg, len(results)),
	})
}
