package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/goflix/backend/internal/hls"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// probeMediaInfo probes a media file and returns probe info
func (s *Server) probeMediaInfo(filePath string) (*mediaProbeInfo, error) {
	probeInfo, err := hls.ProbeMedia(s.config.FFProbePath, filePath)
	if err != nil {
		return nil, err
	}
	return &mediaProbeInfo{ProbeInfo: probeInfo}, nil
}

// GetPrimaryVideoStream returns the primary video stream
func (m *mediaProbeInfo) GetPrimaryVideoStream() *hls.StreamInfo {
	if m.ProbeInfo == nil {
		return nil
	}
	return m.ProbeInfo.GetPrimaryVideoStream()
}

// GetAudioStreams returns all audio streams
func (m *mediaProbeInfo) GetAudioStreams() []hls.StreamInfo {
	if m.ProbeInfo == nil {
		return nil
	}
	return m.ProbeInfo.GetAudioStreams()
}

// GetSubtitleStreams returns all subtitle streams
func (m *mediaProbeInfo) GetSubtitleStreams() []hls.StreamInfo {
	if m.ProbeInfo == nil {
		return nil
	}
	return m.ProbeInfo.GetSubtitleStreams()
}

// canDirectStream checks if a file can be streamed directly without transcoding
func (s *Server) canDirectStream(probeInfo *mediaProbeInfo) bool {
	if probeInfo == nil || probeInfo.ProbeInfo == nil {
		return false
	}

	videoStream := probeInfo.GetPrimaryVideoStream()
	if videoStream == nil {
		return false
	}

	// Check if video codec is browser-compatible
	codec := strings.ToLower(videoStream.CodecName)
	browserCompatibleCodecs := map[string]bool{
		"h264": true,
		"avc":  true,
		"avc1": true,
	}

	if !browserCompatibleCodecs[codec] {
		return false
	}

	// For direct streaming, we assume MP4 container is required
	// The actual container check would require additional probing
	// For now, we'll be conservative and allow it if codec is compatible
	return true
}

// needSubtitleTranscoding checks if subtitle transcoding is needed
func (s *Server) needSubtitleTranscoding(fileID uuid.UUID, subtitleTrackID uuid.UUID) bool {
	if subtitleTrackID == uuid.Nil {
		return false
	}

	var codec sql.NullString
	err := s.db.QueryRow(`
		SELECT codec 
		FROM media_subtitle_tracks 
		WHERE id = $1 AND media_file_id = $2
	`, subtitleTrackID, fileID).Scan(&codec)
	if err != nil {
		return false
	}

	if !codec.Valid {
		return false
	}

	// Bitmap subtitles need transcoding
	bitmapCodecs := map[string]bool{
		"pgssub":            true,
		"hdmv_pgs_subtitle": true,
		"vobsub":            true,
		"dvd_subtitle":      true,
		"dvb_subtitle":      true,
	}

	return bitmapCodecs[strings.ToLower(codec.String)]
}

// hlsSessionOptions contains options for creating an HLS session
type hlsSessionOptions struct {
	SessionID        string
	Token            string
	FileID           uuid.UUID
	FilePath         string
	Profile          streamProfile
	AudioTrackIndex  *int
	StartTime        float64
	DurationSeconds  int
	ProbeInfo        *mediaProbeInfo
	AudioTrackID     uuid.UUID
	SubtitleTrackID  uuid.UUID
	RequestedQuality string
}

// InitializeHLSService initializes the HLS service
func (s *Server) InitializeHLSService() {
	s.hlsService = hls.NewService(
		s.db,
		s.config.TranscoderPath,
		s.config.FFProbePath,
		s.config.HLSCachePath,
	)
}

// createHLSSession creates a new HLS streaming session with LL-HLS support
func (s *Server) createHLSSession(options hlsSessionOptions) (*hlsSession, error) {
	if s.hlsService == nil {
		return nil, fmt.Errorf("HLS service not initialized")
	}

	ctx, cancel := context.WithCancel(context.Background())
	sessionDir := filepath.Join(s.config.HLSCachePath, options.SessionID)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create session directory: %w", err)
	}

	// Build HLS options for LL-HLS (Low Latency HLS)
	var variants []hls.VariantConfig
	if options.Profile.Height > 0 {
		variants = []hls.VariantConfig{
			{
				Name:       "v0",
				Resolution: fmt.Sprintf("%dx%d", options.Profile.Height*16/9, options.Profile.Height),
				Bitrate:    options.Profile.VideoBitrate,
				Maxrate:    options.Profile.VideoBitrate,
				Bufsize:    options.Profile.VideoBitrate,
			},
		}
	} else {
		// Original quality - use source resolution
		if options.ProbeInfo != nil {
			videoStream := options.ProbeInfo.GetPrimaryVideoStream()
			if videoStream != nil && videoStream.Width != nil && videoStream.Height != nil {
				variants = []hls.VariantConfig{
					{
						Name:       "v0",
						Resolution: fmt.Sprintf("%dx%d", *videoStream.Width, *videoStream.Height),
						Bitrate:    "0",
						Maxrate:    "0",
						Bufsize:    "0",
					},
				}
			}
		}
		if len(variants) == 0 {
			variants = []hls.VariantConfig{
				{Name: "v0", Resolution: "1920x1080", Bitrate: "6000k", Maxrate: "7200k", Bufsize: "12000k"},
			}
		}
	}

	// Build audio track configurations
	audioTracks := []hls.AudioTrackConfig{}
	if options.ProbeInfo != nil {
		audioStreams := options.ProbeInfo.GetAudioStreams()
		for i, audioStream := range audioStreams {
			lang := audioStream.Language
			if lang == "" {
				lang = "und"
			}
			name := audioStream.Title
			if name == "" {
				name = fmt.Sprintf("Audio %d", i+1)
			}
			defaultTrack := false
			if audioStream.Default != nil && *audioStream.Default == 1 {
				defaultTrack = true
			}
			// Compare absolute stream index (audioStream.Index) with requested absolute index
			if options.AudioTrackIndex != nil && audioStream.Index == *options.AudioTrackIndex {
				defaultTrack = true
			}
			// Use absolute stream index for FFmpeg mapping (0:a:Index)
			// The transcoder expects absolute stream index, not audio-specific index
			audioTracks = append(audioTracks, hls.AudioTrackConfig{
				Index:    audioStream.Index, // Use absolute stream index for FFmpeg mapping
				Language: lang,
				Name:     name,
				Default:  defaultTrack,
			})
		}
	}

	// Build subtitle track configurations for dynamic switching
	subtitleTracks := []hls.SubtitleTrackConfig{}
	if options.ProbeInfo != nil {
		subtitleStreams := options.ProbeInfo.GetSubtitleStreams()
		for i, subtitleStream := range subtitleStreams {
			lang := subtitleStream.Language
			if lang == "" {
				lang = "und"
			}
			name := subtitleStream.Title
			if name == "" {
				name = fmt.Sprintf("Subtitle %d", i+1)
			}
			defaultTrack := false
			if subtitleStream.Default != nil && *subtitleStream.Default == 1 {
				defaultTrack = true
			}
			forcedTrack := false
			if subtitleStream.Forced != nil && *subtitleStream.Forced == 1 {
				forcedTrack = true
			}
			// Use absolute stream index for FFmpeg mapping (0:s:Index)
			// The transcoder expects absolute stream index, not subtitle-specific index
			subtitleTracks = append(subtitleTracks, hls.SubtitleTrackConfig{
				Index:    subtitleStream.Index, // Use absolute stream index for FFmpeg mapping
				Language: lang,
				Name:     name,
				Default:  defaultTrack,
				Forced:   forcedTrack,
			})
		}
	}

	// LL-HLS settings: shorter segments for lower latency (2 seconds)
	segmentTime := 2
	hlsOpts := hls.HLSOptions{
		InputPath:      options.FilePath,
		OutputDir:      sessionDir,
		SegmentTime:    segmentTime,
		PlaylistType:   "event", // Use "event" for LL-HLS streaming (allows live updates without ENDLIST)
		SegmentType:    "fmp4",  // Fragmented MP4 for better compatibility
		VideoCodec:     "h264",
		AudioCodec:     "aac",
		Variants:       variants,
		AudioTracks:    audioTracks,
		SubtitleTracks: subtitleTracks,
	}

	// Run transcoding in background using the service's transcoder
	transcodingDone := make(chan error, 1)
	go func() {
		err := s.hlsService.Transcoder.BuildHLSPackage(ctx, hlsOpts)
		transcodingDone <- err

		// Update session state based on result
		if sessionVal, ok := s.hlsSessions.Load(options.SessionID); ok {
			session := sessionVal.(*hlsSession)
			session.mu.Lock()
			if err != nil {
				session.State = "failed"
				s.logDebug("HLS transcoding failed for session %s: %v", options.SessionID, err)
			} else {
				session.State = "ready"
				s.logDebug("HLS transcoding completed successfully for session %s", options.SessionID)
			}
			session.mu.Unlock()
		}
	}()

	session := &hlsSession{
		SessionID:    options.SessionID,
		FileID:       options.FileID,
		Token:        options.Token,
		OutputDir:    sessionDir,
		Cancel:       cancel,
		StartTime:    options.StartTime,
		CreatedAt:    time.Now(),
		LastAccessed: time.Now(),
		Variants:     variants,
		AudioTracks:  audioTracks,
		State:        "transcoding",
	}

	// Set cleanup timer (10 minutes)
	session.CleanupTimer = time.AfterFunc(10*time.Minute, func() {
		s.cleanupHLSSession(options.SessionID)
	})

	s.hlsSessions.Store(options.SessionID, session)

	// Start monitoring goroutine to generate master playlist when variant is ready
	go s.monitorAndGenerateMasterPlaylist(options.SessionID, sessionDir, variants, audioTracks)

	return session, nil
}

// monitorAndGenerateMasterPlaylist monitors for variant playlist creation and generates master.m3u8
func (s *Server) monitorAndGenerateMasterPlaylist(sessionID, sessionDir string, variants []hls.VariantConfig, audioTracks []hls.AudioTrackConfig) {
	// Wait for first variant playlist to be created
	_, err := s.waitForVariantPlaylist(sessionDir, 30*time.Second)
	if err != nil {
		s.logDebug("Failed to wait for variant playlist for session %s: %v", sessionID, err)
		// Update session state to failed
		if sessionVal, ok := s.hlsSessions.Load(sessionID); ok {
			session := sessionVal.(*hlsSession)
			session.mu.Lock()
			session.State = "failed"
			session.mu.Unlock()
		}
		return
	}

	// Generate master playlist
	sessionVal, ok := s.hlsSessions.Load(sessionID)
	if !ok {
		return // Session was cleaned up
	}
	session := sessionVal.(*hlsSession)

	if err := s.generateMasterPlaylistForSession(session, variants, audioTracks); err != nil {
		s.logDebug("Failed to generate master playlist for session %s: %v", sessionID, err)
		return
	}

	// Update session state to ready
	session.mu.Lock()
	session.State = "ready"
	session.mu.Unlock()

	s.logDebug("Master playlist generated for session %s", sessionID)
}

// cleanupHLSSession cleans up an HLS session
func (s *Server) cleanupHLSSession(sessionID string) {
	if session, ok := s.hlsSessions.LoadAndDelete(sessionID); ok {
		sess := session.(*hlsSession)
		sess.mu.Lock()
		defer sess.mu.Unlock()

		if sess.Cancel != nil {
			sess.Cancel()
		}
		if sess.CleanupTimer != nil {
			sess.CleanupTimer.Stop()
		}
		if sess.FFmpegCmd != nil && sess.FFmpegCmd.Process != nil {
			sess.FFmpegCmd.Process.Kill()
		}

		// Remove session directory
		if sess.OutputDir != "" {
			os.RemoveAll(sess.OutputDir)
		}
	}
}

// cleanupHLSSessionOnRequest cleans up an HLS session via API request
func (s *Server) cleanupHLSSessionOnRequest(sessionID string) {
	sessionVal, ok := s.hlsSessions.Load(sessionID)
	if !ok {
		return
	}
	session := sessionVal.(*hlsSession)
	session.mu.Lock()
	defer session.mu.Unlock()

	// Cancel transcoding if still running
	if session.Cancel != nil {
		session.Cancel()
	}
	if session.FFmpegCmd != nil && session.FFmpegCmd.Process != nil {
		session.FFmpegCmd.Process.Kill()
	}

	// Remove from map
	s.hlsSessions.Delete(sessionID)

	// Cleanup files
	if session.OutputDir != "" {
		go func() {
			time.Sleep(5 * time.Second) // Give time for any in-flight requests
			os.RemoveAll(session.OutputDir)
		}()
	}
}

// cleanupHLSSessionHandler handles cleanup requests
func (s *Server) cleanupHLSSessionHandler(c *gin.Context) {
	sessionID := c.Param("sessionId")
	s.cleanupHLSSessionOnRequest(sessionID)
	c.JSON(http.StatusOK, gin.H{"status": "cleaned up"})
}

// getHLSStreamStats returns streaming statistics for a session
func (s *Server) getHLSStreamStats(c *gin.Context) {
	sessionID := c.Param("sessionId")

	sessionVal, ok := s.hlsSessions.Load(sessionID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	session := sessionVal.(*hlsSession)
	session.mu.Lock()
	defer session.mu.Unlock()

	// Check if master playlist exists
	masterPath := filepath.Join(session.OutputDir, "master.m3u8")
	ready := session.State == "ready"
	if !ready {
		// Double-check by looking for master or variant playlist
		if _, err := os.Stat(masterPath); err == nil {
			ready = true
			session.State = "ready"
		} else {
			// Check if variant playlist exists
			variantPath := filepath.Join(session.OutputDir, "v0", "index.m3u8")
			if _, err := os.Stat(variantPath); err == nil {
				ready = true
				// Try to generate master playlist
				if err := s.generateMasterPlaylistForSession(session, session.Variants, session.AudioTracks); err == nil {
					session.State = "ready"
				}
			}
		}
	}

	// Get session info
	stats := gin.H{
		"session_id":    sessionID,
		"ready":         ready,
		"state":         session.State,
		"created_at":    session.CreatedAt,
		"last_accessed": session.LastAccessed,
	}

	c.JSON(http.StatusOK, stats)
}

// waitForVariantPlaylist waits for a variant playlist to be created with exponential backoff
func (s *Server) waitForVariantPlaylist(sessionDir string, maxWait time.Duration) (string, error) {
	startTime := time.Now()
	waitIntervals := []time.Duration{200 * time.Millisecond, 500 * time.Millisecond, 1 * time.Second}
	intervalIndex := 0

	for time.Since(startTime) < maxWait {
		// Check for variant playlists (v0, v1, v2, etc.)
		for i := 0; i < 10; i++ {
			variantPath := filepath.Join(sessionDir, fmt.Sprintf("v%d", i), "index.m3u8")
			if _, err := os.Stat(variantPath); err == nil {
				return variantPath, nil
			}
		}

		// Wait before next check
		if intervalIndex < len(waitIntervals) {
			time.Sleep(waitIntervals[intervalIndex])
			if intervalIndex < len(waitIntervals)-1 {
				intervalIndex++
			}
		} else {
			time.Sleep(1 * time.Second) // Continue with 1s intervals
		}
	}

	return "", fmt.Errorf("timeout waiting for variant playlist after %v", maxWait)
}

// generateMasterPlaylistForSession generates master.m3u8 for a session
func (s *Server) generateMasterPlaylistForSession(session *hlsSession, variants []hls.VariantConfig, audioTracks []hls.AudioTrackConfig) error {
	// Get video and audio codec from session context (default to h264/aac)
	videoCodec := "h264"
	audioCodec := "aac"

	return hls.GenerateMasterPlaylist(session.OutputDir, variants, audioTracks, videoCodec, audioCodec)
}

// isPlaylistComplete checks if a playlist file is complete and valid
// For variant playlists (isVariant=true), checks for TARGETDURATION
// For master playlists (isVariant=false), checks for at least one variant entry
func (s *Server) isPlaylistComplete(playlistPath string, isVariant bool) bool {
	data, err := os.ReadFile(playlistPath)
	if err != nil {
		return false
	}

	content := string(data)

	if isVariant {
		// Variant playlist must have TARGETDURATION
		return strings.Contains(content, "#EXT-X-TARGETDURATION") || strings.Contains(content, "TARGETDURATION")
	} else {
		// Master playlist must have at least one variant (EXT-X-STREAM-INF)
		return strings.Contains(content, "#EXT-X-STREAM-INF") || strings.Contains(content, "STREAM-INF")
	}
}

// serveHLSResource serves HLS playlist and segment files
func (s *Server) serveHLSResource(c *gin.Context) {
	sessionID := c.Param("sessionId")
	resource := c.Param("resource")

	// Handle special endpoints: /stats (requires auth)
	normalizedResource := strings.TrimPrefix(resource, "/")
	if normalizedResource == "stats" {
		// This is a stats request - check auth first
		if !s.authenticateContext(c) {
			return
		}
		s.getHLSStreamStats(c)
		return
	}

	// Get session first to access stored token
	sessionVal, ok := s.hlsSessions.Load(sessionID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	session := sessionVal.(*hlsSession)

	// Get token from query parameter, or fall back to session's stored token
	// This allows HLS.js to request variant playlists (v0/index.m3u8) without tokens in query
	token := c.Query("token")
	if token == "" {
		session.mu.RLock()
		token = session.Token
		session.mu.RUnlock()
	}

	// Validate token
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token required"})
		return
	}

	_, err := jwt.ParseWithClaims(token, &streamTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWTSecret), nil
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	// Update last accessed time
	session.mu.Lock()
	session.LastAccessed = time.Now()
	session.mu.Unlock()

	// Handle playlist requests - FFmpeg creates master.m3u8 and v0/index.m3u8, v1/index.m3u8, etc.
	resourcePath := filepath.Join(session.OutputDir, strings.TrimPrefix(resource, "/"))

	// Normalize resource path (remove leading slash if present) - already done above

	// If requesting index.m3u8 or playlist.m3u8 at root, serve the master playlist
	if normalizedResource == "index.m3u8" || normalizedResource == "playlist.m3u8" {
		masterPath := filepath.Join(session.OutputDir, "master.m3u8")
		if _, err := os.Stat(masterPath); err == nil {
			resourcePath = masterPath
		} else {
			// Master doesn't exist - try to generate it from variant playlists
			session.mu.RLock()
			variants := session.Variants
			audioTracks := session.AudioTracks
			session.mu.RUnlock()

			// Check if at least one variant playlist exists
			variantPath := filepath.Join(session.OutputDir, "v0", "index.m3u8")
			if _, err := os.Stat(variantPath); err == nil {
				// Variant exists - generate master playlist on-the-fly
				if err := s.generateMasterPlaylistForSession(session, variants, audioTracks); err == nil {
					// Master playlist generated successfully
					resourcePath = masterPath
				} else {
					// Generation failed, serve variant directly as fallback
					resourcePath = variantPath
				}
			} else {
				// No variant yet - check if transcoding has started
				initPath := filepath.Join(session.OutputDir, "v0", "init_0.mp4")
				if _, err := os.Stat(initPath); err == nil {
					// Transcoding started - wait for variant with exponential backoff (non-blocking check)
					if variantPath, err := s.waitForVariantPlaylist(session.OutputDir, 2*time.Second); err == nil {
						// Variant found - generate master
						if err := s.generateMasterPlaylistForSession(session, variants, audioTracks); err == nil {
							resourcePath = masterPath
						} else {
							resourcePath = variantPath
						}
					} else {
						// Still not ready - return valid master playlist with placeholder variant
						c.Header("Content-Type", "application/vnd.apple.mpegurl")
						c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
						c.Header("Retry-After", "1")
						// Return valid master playlist with at least one variant for HLS.js to parse
						codecs := hls.GetCodecString("h264", "aac")
						var resolution string = "1920x1080"
						if len(variants) > 0 && variants[0].Resolution != "" {
							resolution = variants[0].Resolution
						}
						minimalPlaylist := fmt.Sprintf("#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-INDEPENDENT-SEGMENTS\n#EXT-X-STREAM-INF:BANDWIDTH=1000000,RESOLUTION=%s,CODECS=\"%s\"\nv0/index.m3u8\n", resolution, codecs)
						c.String(http.StatusOK, minimalPlaylist)
						return
					}
				} else {
					// Transcoding hasn't started yet - return valid master playlist with placeholder
					c.Header("Content-Type", "application/vnd.apple.mpegurl")
					c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
					c.Header("Retry-After", "2")
					codecs := hls.GetCodecString("h264", "aac")
					var resolution string = "1920x1080"
					if len(variants) > 0 && variants[0].Resolution != "" {
						resolution = variants[0].Resolution
					}
					minimalPlaylist := fmt.Sprintf("#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-INDEPENDENT-SEGMENTS\n#EXT-X-STREAM-INF:BANDWIDTH=1000000,RESOLUTION=%s,CODECS=\"%s\"\nv0/index.m3u8\n", resolution, codecs)
					c.String(http.StatusOK, minimalPlaylist)
					return
				}
			}
		}
	}

	if !strings.HasPrefix(resourcePath, session.OutputDir) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid resource path"})
		return
	}

	// Check if file exists
	if _, err := os.Stat(resourcePath); os.IsNotExist(err) {
		// For playlist files, return a valid master playlist with variant when transcoding
		if strings.HasSuffix(resource, ".m3u8") {
			c.Header("Content-Type", "application/vnd.apple.mpegurl")
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
			c.Header("Retry-After", "2")
			// Return valid master playlist with at least one variant
			session.mu.RLock()
			variants := session.Variants
			session.mu.RUnlock()
			codecs := hls.GetCodecString("h264", "aac")
			var resolution string = "1920x1080"
			if len(variants) > 0 && variants[0].Resolution != "" {
				resolution = variants[0].Resolution
			}
			// Extract variant name from resource path if possible
			variantName := "v0"
			if len(variants) > 0 {
				variantName = variants[0].Name
			}
			minimalPlaylist := fmt.Sprintf("#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-INDEPENDENT-SEGMENTS\n#EXT-X-STREAM-INF:BANDWIDTH=1000000,RESOLUTION=%s,CODECS=\"%s\"\n%s/index.m3u8\n", resolution, codecs, variantName)
			c.String(http.StatusOK, minimalPlaylist)
			return
		}
		// For segments, return 404 if not found
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
		return
	}

	// Set appropriate content type
	if strings.HasSuffix(resource, ".m3u8") {
		c.Header("Content-Type", "application/vnd.apple.mpegurl")
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")

		// Validate playlist completeness before serving
		// For variant playlists, check for TARGETDURATION
		// For master playlists, check for at least one variant
		if strings.Contains(resourcePath, "/v") || strings.Contains(resourcePath, "/a") {
			// This is a variant playlist - check for TARGETDURATION
			if !s.isPlaylistComplete(resourcePath, true) {
				// Playlist is incomplete, return minimal valid playlist with retry
				c.Header("Retry-After", "1")
				// Return minimal variant playlist with TARGETDURATION
				minimalVariantPlaylist := "#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-TARGETDURATION:4\n#EXT-X-INDEPENDENT-SEGMENTS\n#EXTINF:4.0,\nsegment_0.m4s\n"
				c.String(http.StatusOK, minimalVariantPlaylist)
				return
			}
		}
	} else if strings.HasSuffix(resource, ".mp4") || strings.HasSuffix(resource, ".m4s") {
		c.Header("Content-Type", "video/mp4")
		c.Header("Cache-Control", "public, max-age=3600")
	}

	c.File(resourcePath)
}

// getHLSStreamURL returns the HLS stream URL for a media file
func (s *Server) getHLSStreamURL(c *gin.Context) {
	fileIDStr := c.Param("id")
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file ID"})
		return
	}

	// Create or get HLS asset
	filePath, err := s.getMediaFilePath(fileID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "media file not found"})
		return
	}

	ctx := context.Background()
	asset, err := s.hlsService.CreateOrGetAsset(ctx, fileID, filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create asset"})
		return
	}

	// Process asset if not ready
	if asset.Status != "ready" {
		go func() {
			if err := s.hlsService.ProcessAsset(ctx, asset.ID); err != nil {
				s.logDebug("Failed to process HLS asset: %v", err)
			}
		}()
		c.JSON(http.StatusAccepted, gin.H{
			"status":   "processing",
			"asset_id": asset.ID.String(),
		})
		return
	}

	// Return master playlist URL
	masterURL := fmt.Sprintf("/hls/%s/master.m3u8", asset.ID.String())
	c.JSON(http.StatusOK, gin.H{
		"url":      masterURL,
		"asset_id": asset.ID.String(),
	})
}

// serveHLSMaster serves the master HLS playlist
func (s *Server) serveHLSMaster(c *gin.Context) {
	assetIDStr := c.Param("asset_id")
	assetID, err := uuid.Parse(assetIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset ID"})
		return
	}

	masterPath := s.hlsService.GetMasterPlaylistPath(assetID)
	if !s.hlsService.FileExists(masterPath) {
		c.JSON(http.StatusNotFound, gin.H{"error": "master playlist not found"})
		return
	}

	c.Header("Content-Type", "application/vnd.apple.mpegurl")
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.File(masterPath)
}

// serveHLSVariant serves a variant HLS playlist
func (s *Server) serveHLSVariant(c *gin.Context) {
	assetIDStr := c.Param("asset_id")
	variantName := c.Param("variant")

	assetID, err := uuid.Parse(assetIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset ID"})
		return
	}

	variantPath := s.hlsService.GetVariantPlaylistPath(assetID, variantName)
	if !s.hlsService.FileExists(variantPath) {
		c.JSON(http.StatusNotFound, gin.H{"error": "variant playlist not found"})
		return
	}

	c.Header("Content-Type", "application/vnd.apple.mpegurl")
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.File(variantPath)
}

// serveHLSSegment serves an HLS segment file
func (s *Server) serveHLSSegment(c *gin.Context) {
	assetIDStr := c.Param("asset_id")
	variantName := c.Param("variant")
	segmentName := c.Param("segment")

	assetID, err := uuid.Parse(assetIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset ID"})
		return
	}

	segmentPath := s.hlsService.GetSegmentPath(assetID, variantName, segmentName)
	if !s.hlsService.FileExists(segmentPath) {
		c.JSON(http.StatusNotFound, gin.H{"error": "segment not found"})
		return
	}

	c.Header("Content-Type", "video/mp4")
	c.Header("Cache-Control", "public, max-age=3600")
	c.File(segmentPath)
}
