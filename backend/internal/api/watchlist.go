package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/goflix/backend/internal/models"
	"github.com/google/uuid"
)

func (s *Server) getWatchHistory(c *gin.Context) {
	profileIDStr := c.Query("profile_id")
	if profileIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "profile_id required"})
		return
	}

	profileID, err := uuid.Parse(profileIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid profile ID"})
		return
	}

	rows, err := s.db.Query(`
		SELECT id, profile_id, media_id, episode_id, watched_seconds, total_seconds,
		       completed, last_watched_at, created_at
		FROM watch_history WHERE profile_id = $1 ORDER BY last_watched_at DESC
	`, profileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query watch history"})
		return
	}
	defer rows.Close()

	var history []models.WatchHistory
	for rows.Next() {
		var h models.WatchHistory
		err := rows.Scan(
			&h.ID, &h.ProfileID, &h.MediaID, &h.EpisodeID,
			&h.WatchedSeconds, &h.TotalSeconds, &h.Completed,
			&h.LastWatchedAt, &h.CreatedAt,
		)
		if err != nil {
			continue
		}
		history = append(history, h)
	}

	c.JSON(http.StatusOK, history)
}

func (s *Server) updateWatchHistory(c *gin.Context) {
	var h models.WatchHistory
	if err := c.ShouldBindJSON(&h); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Upsert watch history - delete existing first, then insert
	_, err := s.db.Exec(`
		DELETE FROM watch_history 
		WHERE profile_id = $1 
		AND COALESCE(media_id, '00000000-0000-0000-0000-000000000000'::uuid) = COALESCE($2, '00000000-0000-0000-0000-000000000000'::uuid)
		AND COALESCE(episode_id, '00000000-0000-0000-0000-000000000000'::uuid) = COALESCE($3, '00000000-0000-0000-0000-000000000000'::uuid)
	`, h.ProfileID, h.MediaID, h.EpisodeID)

	if err == nil {
		_, err = s.db.Exec(`
			INSERT INTO watch_history (profile_id, media_id, episode_id, watched_seconds, total_seconds, completed)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, h.ProfileID, h.MediaID, h.EpisodeID, h.WatchedSeconds, h.TotalSeconds, h.Completed)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update watch history"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Watch history updated"})
}
