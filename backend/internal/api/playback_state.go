package api

import (
	"database/sql"
	"net/http"

	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PlaybackStateRequest struct {
	MediaFileID        string  `json:"media_file_id" binding:"required"`
	CurrentTimeSeconds float64 `json:"current_time_seconds"`
	Watched            bool    `json:"watched"`
}

type PlaybackStateResponse struct {
	MediaFileID        string    `json:"media_file_id"`
	CurrentTimeSeconds float64   `json:"current_time_seconds"`
	Watched            bool      `json:"watched"`
	LastPlayedAt       time.Time `json:"last_played_at"`
}

func (s *Server) getPlaybackState(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	mediaFileID := c.Param("media_file_id")
	fileID, err := uuid.Parse(mediaFileID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media_file_id"})
		return
	}

	userUUID, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID"})
		return
	}
	parsedUserID, err := uuid.Parse(userUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID"})
		return
	}

	var state PlaybackStateResponse
	var currentTime sql.NullFloat64
	var lastPlayedAt sql.NullTime
	err = s.db.QueryRow(`
		SELECT current_time_seconds, watched, last_played_at
		FROM playback_state
		WHERE user_id = $1 AND media_file_id = $2
	`, parsedUserID, fileID).Scan(&currentTime, &state.Watched, &lastPlayedAt)

	if err == sql.ErrNoRows {
		// No playback state found, return defaults
		c.JSON(http.StatusOK, PlaybackStateResponse{
			MediaFileID:        mediaFileID,
			CurrentTimeSeconds: 0,
			Watched:            false,
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	state.MediaFileID = mediaFileID
	if currentTime.Valid {
		state.CurrentTimeSeconds = currentTime.Float64
	}
	if lastPlayedAt.Valid {
		state.LastPlayedAt = lastPlayedAt.Time
	}

	c.JSON(http.StatusOK, state)
}

func (s *Server) updatePlaybackState(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req PlaybackStateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fileID, err := uuid.Parse(req.MediaFileID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media_file_id"})
		return
	}

	userUUID, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID"})
		return
	}
	parsedUserID, err := uuid.Parse(userUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID"})
		return
	}

	// Upsert playback state
	_, err = s.db.Exec(`
		INSERT INTO playback_state (user_id, media_file_id, current_time_seconds, watched, last_played_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		ON CONFLICT (user_id, media_file_id)
		DO UPDATE SET
			current_time_seconds = EXCLUDED.current_time_seconds,
			watched = EXCLUDED.watched,
			last_played_at = NOW(),
			updated_at = NOW()
	`, parsedUserID, fileID, req.CurrentTimeSeconds, req.Watched)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update playback state"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

func (s *Server) getMediaPlaybackState(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	mediaID := c.Param("id")
	parsedMediaID, err := uuid.Parse(mediaID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media ID"})
		return
	}

	userUUID, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID"})
		return
	}
	parsedUserID, err := uuid.Parse(userUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID"})
		return
	}

	// Get playback state for all files of this media
	rows, err := s.db.Query(`
		SELECT 
			mf.id,
			ps.current_time_seconds,
			ps.watched,
			ps.last_played_at
		FROM media_files mf
		LEFT JOIN playback_state ps ON ps.media_file_id = mf.id AND ps.user_id = $1
		WHERE mf.media_id = $2
		ORDER BY mf.created_at
	`, parsedUserID, parsedMediaID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	type FileState struct {
		MediaFileID        string     `json:"media_file_id"`
		CurrentTimeSeconds *float64   `json:"current_time_seconds,omitempty"`
		Watched            bool       `json:"watched"`
		LastPlayedAt       *time.Time `json:"last_played_at,omitempty"`
	}

	var states []FileState
	for rows.Next() {
		var state FileState
		var currentTime sql.NullFloat64
		var lastPlayedAt sql.NullTime
		var fileID uuid.UUID
		err := rows.Scan(&fileID, &currentTime, &state.Watched, &lastPlayedAt)
		if err != nil {
			continue
		}
		state.MediaFileID = fileID.String()
		if currentTime.Valid {
			value := currentTime.Float64
			state.CurrentTimeSeconds = &value
		}
		if lastPlayedAt.Valid {
			state.LastPlayedAt = &lastPlayedAt.Time
		}
		states = append(states, state)
	}

	c.JSON(http.StatusOK, states)
}

func (s *Server) getMediaFileTracks(c *gin.Context) {
	mediaFileID := c.Param("id")
	fileID, err := uuid.Parse(mediaFileID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media_file_id"})
		return
	}

	audioTracks, subtitleTracks := s.loadMediaTracks(fileID)

	c.JSON(http.StatusOK, gin.H{
		"audio_tracks":    audioTracks,
		"subtitle_tracks": subtitleTracks,
	})
}
