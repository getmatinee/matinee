package api

import (
	"database/sql"
	"net/http"
	"strconv"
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

func (s *Server) getRecentPlayback(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	limit := c.DefaultQuery("limit", "20")
	limitInt := 20
	if parsed, err := strconv.Atoi(limit); err == nil && parsed > 0 && parsed <= 100 {
		limitInt = parsed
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

	// Get unfinished items (not watched) within the last 60 days.
	// For TV series we also allow recently completed episodes so we can point to the next unwatched one.
	rows, err := s.db.Query(`
		SELECT 
			ps.media_file_id,
			ps.current_time_seconds,
			ps.watched,
			ps.last_played_at,
			mf.media_id,
			m.title,
			m.poster_url,
			m.media_type
		FROM playback_state ps
		JOIN media_files mf ON ps.media_file_id = mf.id
		JOIN media m ON mf.media_id = m.id
		WHERE ps.user_id = $1
			AND ps.last_played_at > NOW() - INTERVAL '60 days'
			AND (
				ps.watched = false OR 
			    (m.media_type = 'tv_series' AND ps.watched = true)
			)
		ORDER BY ps.last_played_at DESC
		LIMIT $2
	`, parsedUserID, limitInt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	type RecentItem struct {
		MediaFileID        string    `json:"media_file_id"`
		CurrentTimeSeconds float64   `json:"current_time_seconds"`
		Watched            bool      `json:"watched"`
		LastPlayedAt       time.Time `json:"last_played_at"`
		MediaID            string    `json:"media_id"`
		Title              string    `json:"title"`
		PosterURL          *string   `json:"poster_url"`
		MediaType          string    `json:"media_type"`
	}

	var items []RecentItem
	processedMediaIDs := make(map[string]bool) // Track processed media to avoid duplicates

	for rows.Next() {
		var item RecentItem
		var posterURL sql.NullString
		err := rows.Scan(
			&item.MediaFileID,
			&item.CurrentTimeSeconds,
			&item.Watched,
			&item.LastPlayedAt,
			&item.MediaID,
			&item.Title,
			&posterURL,
			&item.MediaType,
		)
		if err != nil {
			continue
		}
		if posterURL.Valid {
			item.PosterURL = &posterURL.String
		}

		// For TV series that are marked as watched, check if there's a next unwatched episode
		if item.MediaType == "tv_series" && item.Watched {
			mediaID, err := uuid.Parse(item.MediaID)
			if err == nil {
				// Check if last played was within 60 days
				sixtyDaysAgo := time.Now().AddDate(0, 0, -60)
				if item.LastPlayedAt.After(sixtyDaysAgo) {
					// Find next unwatched episode
					var nextEpisodeFileID sql.NullString
					err := s.db.QueryRow(`
						SELECT te.media_file_id::text
						FROM tv_episodes te
						JOIN tv_seasons ts ON te.season_id = ts.id
						JOIN tv_series tvs ON ts.series_id = tvs.id
						WHERE tvs.media_id = $1
						  AND te.media_file_id IS NOT NULL
						  AND NOT EXISTS (
							  SELECT 1 FROM playback_state ps2
							  WHERE ps2.media_file_id = te.media_file_id
							    AND ps2.user_id = $2
							    AND ps2.watched = true
						  )
						ORDER BY ts.season_number, te.episode_number
						LIMIT 1
					`, mediaID, parsedUserID).Scan(&nextEpisodeFileID)

					if err == nil && nextEpisodeFileID.Valid {
						// Use next unwatched episode
						item.MediaFileID = nextEpisodeFileID.String
						item.CurrentTimeSeconds = 0
						item.Watched = false
					} else {
						// Fully watched with no upcoming episodes - skip showing it in recents
						continue
					}
				}
			}
		}

		// Avoid duplicates - only add if we haven't seen this media_id yet
		if !processedMediaIDs[item.MediaID] {
			items = append(items, item)
			processedMediaIDs[item.MediaID] = true
		}
	}

	c.JSON(http.StatusOK, items)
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
