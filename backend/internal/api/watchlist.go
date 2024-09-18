package api

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/goflix/backend/internal/models"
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

func (s *Server) getContinueWatching(c *gin.Context) {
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
		SELECT wh.id, wh.profile_id, wh.media_id, wh.episode_id, wh.watched_seconds, wh.total_seconds,
		       wh.completed, wh.last_watched_at, wh.created_at,
		       m.title, m.poster_url, m.media_type
		FROM watch_history wh
		JOIN media m ON wh.media_id = m.id
		WHERE wh.profile_id = $1 AND wh.completed = false
		ORDER BY wh.last_watched_at DESC
		LIMIT 20
	`, profileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query continue watching"})
		return
	}
	defer rows.Close()

	type ContinueWatchingItem struct {
		models.WatchHistory
		Title     string  `json:"title"`
		PosterURL *string `json:"poster_url"`
		MediaType string  `json:"media_type"`
	}

	var items []ContinueWatchingItem
	for rows.Next() {
		var item ContinueWatchingItem
		err := rows.Scan(
			&item.ID, &item.ProfileID, &item.MediaID, &item.EpisodeID,
			&item.WatchedSeconds, &item.TotalSeconds, &item.Completed,
			&item.LastWatchedAt, &item.CreatedAt,
			&item.Title, &item.PosterURL, &item.MediaType,
		)
		if err != nil {
			continue
		}
		items = append(items, item)
	}

	c.JSON(http.StatusOK, items)
}

func (s *Server) getWatchlist(c *gin.Context) {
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
		SELECT w.id, w.profile_id, w.media_id, w.created_at,
		       m.id, m.title, m.overview, m.release_date, m.poster_url, m.backdrop_url,
		       m.media_type, m.rating_average, m.rating_count, m.duration_minutes
		FROM watchlist w
		JOIN media m ON w.media_id = m.id
		WHERE w.profile_id = $1 ORDER BY w.created_at DESC
	`, profileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query watchlist"})
		return
	}
	defer rows.Close()

	var watchlist []models.Watchlist
	for rows.Next() {
		var w models.Watchlist
		var m models.Media
		var releaseDate sql.NullTime
		err := rows.Scan(
			&w.ID, &w.ProfileID, &w.MediaID, &w.CreatedAt,
			&m.ID, &m.Title, &m.Overview, &releaseDate, &m.PosterURL, &m.BackdropURL,
			&m.MediaType, &m.RatingAverage, &m.RatingCount, &m.DurationMinutes,
		)
		if err != nil {
			continue
		}
		if releaseDate.Valid {
			m.ReleaseDate = &releaseDate.Time
		}
		w.Media = &m
		watchlist = append(watchlist, w)
	}

	c.JSON(http.StatusOK, watchlist)
}

func (s *Server) addToWatchlist(c *gin.Context) {
	var req struct {
		ProfileID uuid.UUID `json:"profile_id" binding:"required"`
		MediaID   uuid.UUID `json:"media_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := s.db.Exec(`
		INSERT INTO watchlist (profile_id, media_id)
		VALUES ($1, $2)
		ON CONFLICT (profile_id, media_id) DO NOTHING
	`, req.ProfileID, req.MediaID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add to watchlist"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Added to watchlist"})
}

func (s *Server) removeFromWatchlist(c *gin.Context) {
	id := c.Param("id")
	watchlistID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid watchlist ID"})
		return
	}

	_, err = s.db.Exec("DELETE FROM watchlist WHERE id = $1", watchlistID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove from watchlist"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Removed from watchlist"})
}

