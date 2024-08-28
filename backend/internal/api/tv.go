package api

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/goflix/backend/internal/models"
)

func (s *Server) listTVSeries(c *gin.Context) {
	libraryIDStr := c.Query("library_id")
	query := `
		SELECT m.id, m.title, m.overview, m.release_date, m.poster_url, m.backdrop_url,
		       m.media_type, m.rating_average, m.rating_count, m.created_at, m.updated_at,
		       ts.total_seasons, ts.total_episodes, ts.status
		FROM media m
		JOIN tv_series ts ON m.id = ts.media_id
	`
	var args []interface{}
	if libraryIDStr != "" {
		if libID, err := uuid.Parse(libraryIDStr); err == nil {
			query += " WHERE m.library_id = $1"
			args = append(args, libID)
		}
	}
	query += " ORDER BY m.created_at DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query TV series"})
		return
	}
	defer rows.Close()

	var seriesList []struct {
		models.Media
		TotalSeasons  int     `json:"total_seasons"`
		TotalEpisodes int     `json:"total_episodes"`
		Status        *string `json:"status"`
	}

	for rows.Next() {
		var item struct {
			models.Media
			TotalSeasons  int     `json:"total_seasons"`
			TotalEpisodes int     `json:"total_episodes"`
			Status        *string `json:"status"`
		}
		var releaseDate sql.NullTime
		err := rows.Scan(
			&item.ID, &item.Title, &item.Overview, &releaseDate, &item.PosterURL, &item.BackdropURL,
			&item.MediaType, &item.RatingAverage, &item.RatingCount, &item.CreatedAt, &item.UpdatedAt,
			&item.TotalSeasons, &item.TotalEpisodes, &item.Status,
		)
		if err != nil {
			continue
		}
		if releaseDate.Valid {
			item.ReleaseDate = &releaseDate.Time
		}
		seriesList = append(seriesList, item)
	}

	c.JSON(http.StatusOK, seriesList)
}

func (s *Server) getTVSeries(c *gin.Context) {
	id := c.Param("id")
	mediaID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid series ID"})
		return
	}

	var m models.Media
	var releaseDate sql.NullTime
	err = s.db.QueryRow(`
		SELECT m.id, m.title, m.overview, m.release_date, m.poster_url, m.backdrop_url,
		       m.media_type, m.rating_average, m.rating_count, m.created_at, m.updated_at
		FROM media m WHERE m.id = $1
	`, mediaID).Scan(
		&m.ID, &m.Title, &m.Overview, &releaseDate, &m.PosterURL, &m.BackdropURL,
		&m.MediaType, &m.RatingAverage, &m.RatingCount, &m.CreatedAt, &m.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Series not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load series"})
		return
	}
	if releaseDate.Valid {
		m.ReleaseDate = &releaseDate.Time
	}

	var series models.TVSeries
	err = s.db.QueryRow(`
		SELECT id, media_id, total_seasons, total_episodes, status, first_air_date, last_air_date, root_path
		FROM tv_series WHERE media_id = $1
	`, mediaID).Scan(
		&series.ID, &series.MediaID, &series.TotalSeasons, &series.TotalEpisodes,
		&series.Status, &series.FirstAirDate, &series.LastAirDate, &series.RootPath,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load series metadata"})
		return
	}

	type seasonPayload struct {
		models.TVSeason
		Episodes []models.TVEpisode `json:"episodes"`
	}

	var payload struct {
		models.Media
		Series  models.TVSeries `json:"series"`
		Seasons []seasonPayload `json:"seasons"`
	}
	payload.Media = m
	payload.Series = series

	seasonsRows, err := s.db.Query(`
		SELECT id, series_id, season_number, title, overview, poster_url, air_date, episode_count, created_at, folder_path
		FROM tv_seasons WHERE series_id = $1 ORDER BY season_number
	`, series.ID)
	if err == nil {
		defer seasonsRows.Close()
		for seasonsRows.Next() {
			var season models.TVSeason
			var airDate sql.NullTime
			err := seasonsRows.Scan(
				&season.ID, &season.SeriesID, &season.SeasonNumber, &season.Title, &season.Overview,
				&season.PosterURL, &airDate, &season.EpisodeCount, &season.CreatedAt, &season.FolderPath,
			)
			if err != nil {
				continue
			}
			if airDate.Valid {
				season.AirDate = &airDate.Time
			}

			episodesRows, err := s.db.Query(`
				SELECT id, season_id, episode_number, title, overview, still_url, air_date,
				       duration_minutes, file_path, media_file_id, created_at
				FROM tv_episodes WHERE season_id = $1 ORDER BY episode_number
			`, season.ID)
			seasonPayload := seasonPayload{TVSeason: season}
			if err == nil {
				for episodesRows.Next() {
					var episode models.TVEpisode
					var air sql.NullTime
					var duration sql.NullInt32
					var filePath sql.NullString
					var mediaFileID sql.NullString
					err := episodesRows.Scan(
						&episode.ID, &episode.SeasonID, &episode.EpisodeNumber, &episode.Title,
						&episode.Overview, &episode.StillURL, &air, &duration, &filePath, &mediaFileID, &episode.CreatedAt,
					)
					if err != nil {
						continue
					}
					if air.Valid {
						episode.AirDate = &air.Time
					}
					if duration.Valid {
						value := int(duration.Int32)
						episode.DurationMinutes = &value
					}
					if filePath.Valid {
						episode.FilePath = stringPtr(filePath.String)
					}
					if mediaFileID.Valid {
						if parsed, err := uuid.Parse(mediaFileID.String); err == nil {
							episode.MediaFileID = &parsed
							episode.AudioTracks, episode.SubtitleTracks = s.loadMediaTracks(parsed)
						}
					}
					seasonPayload.Episodes = append(seasonPayload.Episodes, episode)
				}
				episodesRows.Close()
			}
			payload.Seasons = append(payload.Seasons, seasonPayload)
		}
	}

	c.JSON(http.StatusOK, payload)
}

func (s *Server) getTVSeasons(c *gin.Context) {
	id := c.Param("id")
	mediaID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid series ID"})
		return
	}

	// Get series ID
	var seriesID uuid.UUID
	err = s.db.QueryRow("SELECT id FROM tv_series WHERE media_id = $1", mediaID).Scan(&seriesID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Series not found"})
		return
	}

	rows, err := s.db.Query(`
		SELECT id, series_id, season_number, title, overview, poster_url, air_date, episode_count, created_at, folder_path
		FROM tv_seasons WHERE series_id = $1 ORDER BY season_number
	`, seriesID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query seasons"})
		return
	}
	defer rows.Close()

	var seasons []models.TVSeason
	for rows.Next() {
		var season models.TVSeason
		var airDate sql.NullTime
		err := rows.Scan(
			&season.ID, &season.SeriesID, &season.SeasonNumber, &season.Title, &season.Overview,
			&season.PosterURL, &airDate, &season.EpisodeCount, &season.CreatedAt, &season.FolderPath,
		)
		if err != nil {
			continue
		}
		if airDate.Valid {
			season.AirDate = &airDate.Time
		}
		seasons = append(seasons, season)
	}

	c.JSON(http.StatusOK, seasons)
}

func (s *Server) getTVEpisodes(c *gin.Context) {
	id := c.Param("id")
	seasonNumber, err := strconv.Atoi(c.Param("seasonNumber"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid season number"})
		return
	}

	mediaID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid series ID"})
		return
	}

	// Get season ID
	var seasonID uuid.UUID
	err = s.db.QueryRow(`
		SELECT ts.id FROM tv_seasons ts
		JOIN tv_series tvs ON ts.series_id = tvs.id
		WHERE tvs.media_id = $1 AND ts.season_number = $2
	`, mediaID, seasonNumber).Scan(&seasonID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Season not found"})
		return
	}

	rows, err := s.db.Query(`
		SELECT id, season_id, episode_number, title, overview, still_url, air_date,
		       duration_minutes, file_path, media_file_id, created_at
		FROM tv_episodes WHERE season_id = $1 ORDER BY episode_number
	`, seasonID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query episodes"})
		return
	}
	defer rows.Close()

	var episodes []models.TVEpisode
	for rows.Next() {
		var episode models.TVEpisode
		var airDate sql.NullTime
		var duration sql.NullInt32
		var filePath sql.NullString
		var mediaFileID sql.NullString
		err := rows.Scan(
			&episode.ID, &episode.SeasonID, &episode.EpisodeNumber, &episode.Title,
			&episode.Overview, &episode.StillURL, &airDate, &duration, &filePath, &mediaFileID, &episode.CreatedAt,
		)
		if err != nil {
			continue
		}
		if airDate.Valid {
			episode.AirDate = &airDate.Time
		}
		if duration.Valid {
			value := int(duration.Int32)
			episode.DurationMinutes = &value
		}
		if filePath.Valid {
			episode.FilePath = stringPtr(filePath.String)
		}
		if mediaFileID.Valid {
			if parsed, err := uuid.Parse(mediaFileID.String); err == nil {
				episode.MediaFileID = &parsed
				episode.AudioTracks, episode.SubtitleTracks = s.loadMediaTracks(parsed)
			}
		}
		episodes = append(episodes, episode)
	}

	c.JSON(http.StatusOK, episodes)
}

func (s *Server) streamEpisode(c *gin.Context) {
	episodeID := c.Param("episodeId")
	episodeUUID, err := uuid.Parse(episodeID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid episode ID"})
		return
	}

	var filePath string
	err = s.db.QueryRow(`
		SELECT file_path FROM tv_episodes WHERE id = $1
	`, episodeUUID).Scan(&filePath)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Episode not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load episode file"})
		return
	}

	fullPath := filepath.Join(s.config.MediaPath, filePath)
	if _, err := os.Stat(fullPath); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found on disk"})
		return
	}

	c.Header("Content-Type", "video/mp4")
	c.Header("Accept-Ranges", "bytes")
	c.File(fullPath)
}

func (s *Server) loadMediaTracks(mediaFileID uuid.UUID) ([]models.MediaAudioTrack, []models.MediaSubtitleTrack) {
	var audio []models.MediaAudioTrack
	rows, err := s.db.Query(`
		SELECT id, media_file_id, language, codec, channels, bitrate, default_track, forced_track, track_index, created_at
		FROM media_audio_tracks WHERE media_file_id = $1 ORDER BY COALESCE(track_index, 0)
	`, mediaFileID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var track models.MediaAudioTrack
			var language sql.NullString
			var codec sql.NullString
			var channels sql.NullString
			var bitrate sql.NullInt64
			var trackIndex sql.NullInt32
			if err := rows.Scan(
				&track.ID,
				&track.MediaFileID,
				&language,
				&codec,
				&channels,
				&bitrate,
				&track.Default,
				&track.Forced,
				&trackIndex,
				&track.CreatedAt,
			); err == nil {
				if language.Valid {
					track.Language = stringPtr(language.String)
				}
				if codec.Valid {
					track.Codec = stringPtr(codec.String)
				}
				if channels.Valid {
					track.Channels = stringPtr(channels.String)
				}
				if bitrate.Valid {
					value := int(bitrate.Int64)
					track.Bitrate = &value
				}
				if trackIndex.Valid {
					value := int(trackIndex.Int32)
					track.TrackIndex = &value
				}
				audio = append(audio, track)
			}
		}
	}

	var subs []models.MediaSubtitleTrack
	rows, err = s.db.Query(`
		SELECT id, media_file_id, language, codec, default_track, forced_track, track_index, created_at
		FROM media_subtitle_tracks WHERE media_file_id = $1 ORDER BY COALESCE(track_index, 0)
	`, mediaFileID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var track models.MediaSubtitleTrack
			var language sql.NullString
			var codec sql.NullString
			var trackIndex sql.NullInt32
			if err := rows.Scan(
				&track.ID,
				&track.MediaFileID,
				&language,
				&codec,
				&track.Default,
				&track.Forced,
				&trackIndex,
				&track.CreatedAt,
			); err == nil {
				if language.Valid {
					track.Language = stringPtr(language.String)
				}
				if codec.Valid {
					track.Codec = stringPtr(codec.String)
				}
				if trackIndex.Valid {
					value := int(trackIndex.Int32)
					track.TrackIndex = &value
				}
				subs = append(subs, track)
			}
		}
	}

	return audio, subs
}
