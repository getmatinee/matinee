package api

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/goflix/backend/internal/hls"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// mediaProbeInfo wraps hls.ProbeInfo for use in streaming
type mediaProbeInfo struct {
	ProbeInfo *hls.ProbeInfo // Capitalized to export the field
}

type streamProfile struct {
	Name         string
	Height       int
	VideoBitrate string
	AudioBitrate string
}

var streamProfiles = map[string]streamProfile{
	"original": {Name: "Original"},
	"1080p":    {Name: "1080p", Height: 1080, VideoBitrate: "6000k", AudioBitrate: "192k"},
	"720p":     {Name: "720p", Height: 720, VideoBitrate: "3500k", AudioBitrate: "160k"},
	"480p":     {Name: "480p", Height: 480, VideoBitrate: "1800k", AudioBitrate: "128k"},
}

type streamSessionRequest struct {
	MediaFileID     string   `json:"media_file_id" binding:"required"`
	Quality         string   `json:"quality"`
	AudioTrackID    *string  `json:"audio_track_id"`
	SubtitleTrackID *string  `json:"subtitle_track_id"`
	StartTime       *float64 `json:"start_time"` // Optional start time in seconds for seeking
}

type streamSessionResponse struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
	Duration  *int      `json:"duration,omitempty"` // Duration in seconds
	Format    string    `json:"format,omitempty"`   // "hls" or "mp4"
}

type streamTokenClaims struct {
	FileID          string   `json:"file_id"`
	Quality         string   `json:"quality"`
	AudioTrackID    string   `json:"audio_track_id,omitempty"`
	SubtitleTrackID string   `json:"subtitle_track_id,omitempty"`
	StartTime       *float64 `json:"start_time,omitempty"` // Start time in seconds for seeking
	jwt.RegisteredClaims
}

func (s *Server) createStreamSession(c *gin.Context) {
	var req streamSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fileID, err := uuid.Parse(req.MediaFileID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media_file_id"})
		return
	}

	requestedQuality := strings.ToLower(strings.TrimSpace(req.Quality))
	if requestedQuality == "" {
		requestedQuality = "original"
	}

	var audioTrackID uuid.UUID
	if req.AudioTrackID != nil {
		if parsed, err := uuid.Parse(*req.AudioTrackID); err == nil {
			audioTrackID = parsed
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid audio_track_id"})
			return
		}
	}

	var subtitleTrackID uuid.UUID
	if req.SubtitleTrackID != nil {
		if parsed, err := uuid.Parse(*req.SubtitleTrackID); err == nil {
			subtitleTrackID = parsed
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subtitle_track_id"})
			return
		}
	}

	if err := s.ensureTracksBelongToFile(fileID, audioTrackID, subtitleTrackID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	filePath, err := s.getMediaFilePath(fileID)
	if err != nil {
		s.logDebug("Failed to resolve media path for %s: %v", fileID, err)
		c.JSON(http.StatusNotFound, gin.H{"error": "media file not found"})
		return
	}

	var probeInfo *mediaProbeInfo
	if info, probeErr := s.probeMediaInfo(filePath); probeErr != nil {
		s.logDebug("ffprobe failed for %s: %v", fileID, probeErr)
	} else {
		probeInfo = info
	}

	expiresAt := time.Now().Add(10 * time.Minute)
	claims := streamTokenClaims{
		FileID:  fileID.String(),
		Quality: requestedQuality,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	if audioTrackID != uuid.Nil {
		claims.AudioTrackID = audioTrackID.String()
	}
	if subtitleTrackID != uuid.Nil {
		claims.SubtitleTrackID = subtitleTrackID.String()
	}
	if req.StartTime != nil && *req.StartTime > 0 {
		claims.StartTime = req.StartTime
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.config.JWTSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate stream token"})
		return
	}

	// Get video duration from media_file
	var duration sql.NullInt32
	err = s.db.QueryRow(`SELECT duration_seconds FROM media_files WHERE id = $1`, fileID).Scan(&duration)
	if err != nil && err != sql.ErrNoRows {
		s.logDebug("Failed to get duration: %v", err)
	}

	// Determine if we need transcoding (which means we should use HLS)
	profile := streamProfiles["original"]
	if p, ok := streamProfiles[requestedQuality]; ok {
		profile = p
	}

	needsTranscoding := true
	if profile.Height == 0 &&
		audioTrackID == uuid.Nil &&
		(subtitleTrackID == uuid.Nil || !s.needSubtitleTranscoding(fileID, subtitleTrackID)) {

		if probeInfo != nil {
			needsTranscoding = !s.canDirectStream(probeInfo)
		} else {
			// Without metadata we optimistically allow direct streaming
			needsTranscoding = false
		}
	}

	var response streamSessionResponse
	if needsTranscoding {
		// Use HLS for transcoded content
		sessionID := uuid.New().String()
		startTime := 0.0
		if req.StartTime != nil {
			startTime = *req.StartTime
		}

		// Convert audio track ID to index (absolute stream index from database)
		var audioTrackIndex *int
		if audioTrackID != uuid.Nil {
			idx, err := s.getTrackIndex("media_audio_tracks", audioTrackID.String(), fileID)
			if err != nil {
				s.logDebug("Failed to get audio track index: %v", err)
			} else if idx != nil {
				audioTrackIndex = idx
			}
		}

		// Create HLS session
		hlsOptions := hlsSessionOptions{
			SessionID:        sessionID,
			Token:            tokenString,
			FileID:           fileID,
			FilePath:         filePath,
			Profile:          profile,
			AudioTrackIndex:  audioTrackIndex,
			StartTime:        startTime,
			ProbeInfo:        probeInfo,
			AudioTrackID:     audioTrackID,
			SubtitleTrackID:  subtitleTrackID,
			RequestedQuality: requestedQuality,
		}
		if duration.Valid {
			hlsOptions.DurationSeconds = int(duration.Int32)
		}
		if _, err := s.createHLSSession(hlsOptions); err != nil {
			s.logDebug("Failed to create HLS session: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create HLS session"})
			return
		}

		response = streamSessionResponse{
			URL:       fmt.Sprintf("/api/stream/hls/%s/playlist.m3u8?token=%s", sessionID, tokenString),
			ExpiresAt: expiresAt,
			Format:    "hls",
		}
	} else {
		// Use direct MP4 for original quality without transcoding
		response = streamSessionResponse{
			URL:       fmt.Sprintf("/api/stream/play?token=%s", tokenString),
			ExpiresAt: expiresAt,
			Format:    "mp4",
		}
	}

	if duration.Valid {
		value := int(duration.Int32)
		response.Duration = &value
	}

	c.JSON(http.StatusOK, response)
}

func (s *Server) playStream(c *gin.Context) {
	tokenString := c.Query("token")
	if tokenString == "" {
		s.logDebug("playStream: token missing")
		c.JSON(http.StatusBadRequest, gin.H{"error": "token required"})
		return
	}

	token, err := jwt.ParseWithClaims(tokenString, &streamTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWTSecret), nil
	})
	if err != nil {
		s.logDebug("playStream: token parse error: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token", "details": err.Error()})
		return
	}
	if !token.Valid {
		s.logDebug("playStream: token invalid")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	claims, ok := token.Claims.(*streamTokenClaims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
		return
	}

	// Store claims in context for transcodeAndStream to access
	c.Set("stream_claims", claims)

	fileID, err := uuid.Parse(claims.FileID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file reference"})
		return
	}

	filePath, err := s.getMediaFilePath(fileID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "media file not found"})
		return
	}

	profile := streamProfiles["original"]
	if p, ok := streamProfiles[strings.ToLower(claims.Quality)]; ok {
		profile = p
	}

	var audioTrackIndex *int
	if claims.AudioTrackID != "" {
		idx, err := s.getTrackIndex("media_audio_tracks", claims.AudioTrackID, fileID)
		if err != nil {
			s.logDebug("Failed to get audio track index for %s: %v", claims.AudioTrackID, err)
			// Continue without audio track selection - will use default
		} else if idx != nil {
			audioTrackIndex = idx
			s.logDebug("Using audio track index: %d", *audioTrackIndex)
		}
	}
	var subtitleTrackIndex *int
	var subtitleCodec *string
	if claims.SubtitleTrackID != "" {
		idx, codec, err := s.getSubtitleTrackInfo(claims.SubtitleTrackID, fileID)
		if err != nil {
			s.logDebug("Failed to get subtitle track info for %s: %v", claims.SubtitleTrackID, err)
			// Continue without subtitle track selection
		} else if idx != nil {
			subtitleTrackIndex = idx
			subtitleCodec = codec
			s.logDebug("Using subtitle track index: %d, codec: %v", *subtitleTrackIndex, codec)
		}
	}

	if profile.Height == 0 {
		// For original quality, check if we need transcoding for audio/subtitle selection
		// Note: Bitmap subtitles (PGSSUB, VOBSUB) can't be embedded, so skip transcoding for those
		needsTranscoding := audioTrackIndex != nil || (subtitleTrackIndex != nil && subtitleCodec != nil && s.isTextSubtitleCodec(*subtitleCodec))

		if !needsTranscoding {
			// Pure original - just serve the file directly
			s.serveFileRange(c, filePath)
			return
		}

		// Need transcoding for track selection, but keep original video quality
		// If transcoding fails (e.g., ffmpeg not available), fall back to serving file directly
		profile = streamProfiles["original"]
		profile.Height = 0 // Signal to keep original resolution
		if err := s.transcodeAndStream(c, filePath, profile, audioTrackIndex, subtitleTrackIndex, subtitleCodec); err != nil {
			if errors.Is(err, contextCanceledError{}) {
				return
			}
			// If transcoding fails, fall back to serving the file directly
			// This maintains backward compatibility when ffmpeg isn't available
			s.logDebug("Transcoding failed for original quality, falling back to direct file serve: %v", err)
			s.serveFileRange(c, filePath)
			return
		}
		return
	}

	if err := s.transcodeAndStream(c, filePath, profile, audioTrackIndex, subtitleTrackIndex, subtitleCodec); err != nil {
		if !errors.Is(err, contextCanceledError{}) {
			s.logDebug("Transcoding failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "transcoding failed", "details": err.Error()})
		}
	}
}

type contextCanceledError struct{}

func (contextCanceledError) Error() string { return "context canceled" }

func (s *Server) ensureTracksBelongToFile(fileID uuid.UUID, audioTrackID, subtitleTrackID uuid.UUID) error {
	if audioTrackID != uuid.Nil {
		var id uuid.UUID
		err := s.db.QueryRow(`SELECT id FROM media_audio_tracks WHERE id = $1 AND media_file_id = $2`, audioTrackID, fileID).Scan(&id)
		if err != nil {
			return errors.New("audio track not found for file")
		}
	}
	if subtitleTrackID != uuid.Nil {
		var id uuid.UUID
		err := s.db.QueryRow(`SELECT id FROM media_subtitle_tracks WHERE id = $1 AND media_file_id = $2`, subtitleTrackID, fileID).Scan(&id)
		if err != nil {
			return errors.New("subtitle track not found for file")
		}
	}
	return nil
}

func (s *Server) getMediaFilePath(fileID uuid.UUID) (string, error) {
	var relative string
	err := s.db.QueryRow(`SELECT file_path FROM media_files WHERE id = $1`, fileID).Scan(&relative)
	if err != nil {
		return "", err
	}
	full := filepath.Join(s.config.MediaPath, relative)
	return filepath.Clean(full), nil
}

func (s *Server) getTrackIndex(table, trackID string, fileID uuid.UUID) (*int, error) {
	id, err := uuid.Parse(trackID)
	if err != nil {
		return nil, fmt.Errorf("invalid track ID: %w", err)
	}
	var idx sql.NullInt32
	err = s.db.QueryRow(fmt.Sprintf(`SELECT track_index FROM %s WHERE id = $1 AND media_file_id = $2`, table), id, fileID).Scan(&idx)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("track not found")
	}
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if !idx.Valid {
		// Track index is NULL - try to find it by order
		if foundIdx := s.findTrackIndexByOrder(table, trackID, fileID); foundIdx != nil {
			return foundIdx, nil
		}
		return nil, fmt.Errorf("track_index is NULL for track %s", trackID)
	}
	value := int(idx.Int32)
	return &value, nil
}

func (s *Server) findTrackIndexByOrder(table, trackID string, fileID uuid.UUID) *int {
	id, err := uuid.Parse(trackID)
	if err != nil {
		return nil
	}
	// Find the position of this track in the ordered list (0-based)
	// Count tracks that come before this one when ordered by track_index or created_at
	var position int
	err = s.db.QueryRow(fmt.Sprintf(`
		SELECT COUNT(*) FROM %s 
		WHERE media_file_id = $1 
		AND id != $2
		AND (
			COALESCE(track_index, 999999) < COALESCE((SELECT track_index FROM %s WHERE id = $2 AND media_file_id = $1), 999999)
			OR (COALESCE(track_index, 999999) = COALESCE((SELECT track_index FROM %s WHERE id = $2 AND media_file_id = $1), 999999)
				AND created_at < (SELECT created_at FROM %s WHERE id = $2 AND media_file_id = $1))
		)
	`, table, table, table, table), fileID, id).Scan(&position)
	if err != nil {
		s.logDebug("Failed to find track position: %v", err)
		return nil
	}
	return &position
}

func (s *Server) getSubtitleTrackInfo(trackID string, fileID uuid.UUID) (*int, *string, error) {
	id, err := uuid.Parse(trackID)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid track ID: %w", err)
	}
	var idx sql.NullInt32
	var codec sql.NullString
	err = s.db.QueryRow(`
		SELECT track_index, codec 
		FROM media_subtitle_tracks 
		WHERE id = $1 AND media_file_id = $2
	`, id, fileID).Scan(&idx, &codec)
	if err == sql.ErrNoRows {
		return nil, nil, fmt.Errorf("track not found")
	}
	if err != nil {
		return nil, nil, fmt.Errorf("database error: %w", err)
	}
	var trackIndex *int
	var trackCodec *string
	if idx.Valid {
		value := int(idx.Int32)
		trackIndex = &value
	} else {
		// Track index is NULL - try to find it by order
		if foundIdx := s.findTrackIndexByOrder("media_subtitle_tracks", trackID, fileID); foundIdx != nil {
			trackIndex = foundIdx
		}
	}
	if codec.Valid {
		trackCodec = &codec.String
	}
	return trackIndex, trackCodec, nil
}

func (s *Server) isTextSubtitleCodec(codec string) bool {
	// Text-based subtitle codecs that can be embedded in MP4
	textCodecs := map[string]bool{
		"subrip":            true,  // SRT
		"ass":               true,  // ASS/SSA
		"mov_text":          true,  // QuickTime text
		"webvtt":            true,  // WebVTT
		"eia_608":           true,  // CEA-608
		"eia_708":           true,  // CEA-708
		"dvd_subtitle":      false, // DVD subtitles are bitmap
		"pgssub":            false, // PGS/SUP - bitmap
		"hdmv_pgs_subtitle": false, // PGS - bitmap
		"vobsub":            false, // VOBSUB - bitmap
		"dvb_subtitle":      false, // DVB subtitles are bitmap
	}
	if supported, ok := textCodecs[strings.ToLower(codec)]; ok {
		return supported
	}
	// Default: assume text-based if not in the list (safer to try)
	return true
}

func (s *Server) serveFileRange(c *gin.Context, fullPath string) {
	file, err := os.Open(fullPath)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file"})
		return
	}

	c.Header("Accept-Ranges", "bytes")
	c.Header("Content-Type", "video/mp4")

	rangeHeader := c.GetHeader("Range")
	if rangeHeader == "" {
		c.Header("Content-Length", fmt.Sprintf("%d", stat.Size()))
		http.ServeContent(c.Writer, c.Request, stat.Name(), stat.ModTime(), file)
		return
	}

	start, end, err := parseRange(rangeHeader, stat.Size())
	if err != nil {
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", stat.Size()))
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return
	}

	_, err = file.Seek(start, io.SeekStart)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to seek file"})
		return
	}

	c.Status(http.StatusPartialContent)
	c.Header("Content-Length", fmt.Sprintf("%d", end-start+1))
	c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, stat.Size()))
	io.CopyN(c.Writer, file, end-start+1)
}

func parseRange(rangeHeader string, size int64) (int64, int64, error) {
	const prefix = "bytes="
	if !strings.HasPrefix(rangeHeader, prefix) {
		return 0, 0, fmt.Errorf("invalid range")
	}
	rangeSpec := strings.TrimPrefix(rangeHeader, prefix)
	parts := strings.Split(rangeSpec, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid range")
	}
	start, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	var end int64
	if parts[1] == "" {
		end = size - 1
	} else {
		end, err = strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return 0, 0, err
		}
	}
	if start > end || end >= size {
		return 0, 0, fmt.Errorf("invalid range")
	}
	return start, end, nil
}

func (s *Server) transcodeAndStream(c *gin.Context, fullPath string, profile streamProfile, audioTrackIndex, subtitleTrackIndex *int, subtitleCodec *string) error {
	ctx := c.Request.Context()

	// Check for start time in token claims for seeking support
	var startTime *float64
	if claims, ok := c.Get("stream_claims"); ok {
		if tokenClaims, ok := claims.(*streamTokenClaims); ok && tokenClaims.StartTime != nil {
			startTime = tokenClaims.StartTime
		}
	}

	args := []string{
		"-hide_banner",
		"-loglevel", "warning",
	}

	// Add start time for seeking if specified
	if startTime != nil && *startTime > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.3f", *startTime))
	}

	args = append(args, "-i", fullPath)

	// Always map video first
	args = append(args, "-map", "0:v:0")

	// Handle audio track selection
	if audioTrackIndex != nil {
		args = append(args, "-map", fmt.Sprintf("0:a:%d", *audioTrackIndex))
	} else {
		// Default to first audio track if none specified
		args = append(args, "-map", "0:a:0")
	}

	// Handle subtitle track - only map if specified and it's a text-based subtitle
	// Bitmap subtitles (PGSSUB, VOBSUB, etc.) can't be embedded in MP4, so skip them
	if subtitleTrackIndex != nil && subtitleCodec != nil && s.isTextSubtitleCodec(*subtitleCodec) {
		args = append(args, "-map", fmt.Sprintf("0:s:%d", *subtitleTrackIndex))
		args = append(args, "-c:s", "mov_text")
		args = append(args, "-disposition:s:0", "default")
	}

	// Video encoding
	if profile.Height > 0 {
		args = append(args,
			"-vf", fmt.Sprintf("scale=-2:%d", profile.Height),
			"-c:v", "libx264",
			"-preset", "veryfast",
			"-profile:v", "main",
			"-crf", "23",
		)
		if profile.VideoBitrate != "" {
			args = append(args, "-b:v", profile.VideoBitrate)
		}
	} else {
		// Keep original video quality
		args = append(args, "-c:v", "copy")
	}

	// Audio encoding
	args = append(args, "-c:a", "aac")
	if profile.AudioBitrate != "" {
		args = append(args, "-b:a", profile.AudioBitrate)
	}

	args = append(args,
		"-movflags", "frag_keyframe+empty_moov+faststart",
		"-f", "mp4",
		"pipe:1",
	)

	// Add Accept-Ranges header for better seeking support
	c.Header("Accept-Ranges", "bytes")

	transcoderPath := s.config.TranscoderPath
	if transcoderPath == "" {
		transcoderPath = "ffmpeg" // Default to ffmpeg in PATH
	}

	s.logDebug("Running transcoder: %s %v", transcoderPath, args)

	cmd := exec.CommandContext(ctx, transcoderPath, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		s.logDebug("Failed to create stdout pipe: %v", err)
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}
	stderr, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		s.logDebug("Failed to start transcoder: %v", err)
		return fmt.Errorf("failed to start transcoder: %w", err)
	}

	defer func() {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	}()

	// Capture stderr for debugging
	var stderrBuf strings.Builder
	go func() {
		io.Copy(&stderrBuf, stderr)
	}()

	c.Header("Content-Type", "video/mp4")
	c.Header("Cache-Control", "no-store")

	if _, err := io.Copy(c.Writer, stdout); err != nil {
		if stderrBuf.Len() > 0 {
			s.logDebug("Transcoder stderr: %s", stderrBuf.String())
		}
		return contextCanceledError{}
	}

	if err := cmd.Wait(); err != nil {
		if stderrBuf.Len() > 0 {
			s.logDebug("Transcoder error: %v, stderr: %s", err, stderrBuf.String())
		}
		return err
	}

	return nil
}
