package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/goflix/backend/internal/models"
)

type MediaListResponse struct {
	Media []models.Media `json:"media"`
	Total int            `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}

func (s *Server) listMedia(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	mediaType := c.Query("type")
	if forcedType, exists := c.Get("forced_media_type"); exists {
		if val, ok := forcedType.(string); ok {
			mediaType = val
		}
	}
	genre := c.Query("genre")
	search := c.Query("search")
	sortBy := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")
	libraryIDStr := c.Query("library_id")

	offset := (page - 1) * limit

	baseQuery := `
		FROM media m
		WHERE 1=1
	`
	selectQuery := `
		SELECT m.id, m.library_id, m.title, m.overview, m.release_date, m.poster_url, m.backdrop_url,
		       m.media_type, m.imdb_id, m.tmdb_id, m.rating_average, m.rating_count,
		       m.duration_minutes, m.created_at, m.updated_at
	`
	args := []interface{}{}
	argPos := 1

	if mediaType != "" {
		baseQuery += fmt.Sprintf(" AND m.media_type = $%d", argPos)
		args = append(args, mediaType)
		argPos++
	}

	if libraryIDStr != "" {
		if libID, err := uuid.Parse(libraryIDStr); err == nil {
			baseQuery += fmt.Sprintf(" AND m.library_id = $%d", argPos)
			args = append(args, libID)
			argPos++
		}
	}

	if genre != "" {
		baseQuery += fmt.Sprintf(`
			AND m.id IN (
				SELECT mg.media_id FROM media_genres mg
				JOIN genres g ON mg.genre_id = g.id
				WHERE g.name ILIKE $%d
			)
		`, argPos)
		args = append(args, "%"+genre+"%")
		argPos++
	}

	if search != "" {
		baseQuery += fmt.Sprintf(" AND m.title ILIKE $%d", argPos)
		args = append(args, "%"+search+"%")
		argPos++
	}

	// Validate sort column
	allowedSorts := map[string]bool{
		"title": true, "release_date": true, "rating_average": true,
		"created_at": true, "duration_minutes": true,
	}
	if !allowedSorts[sortBy] {
		sortBy = "created_at"
	}
	if order != "asc" && order != "desc" {
		order = "desc"
	}

	listQuery := selectQuery + baseQuery + fmt.Sprintf(" ORDER BY m.%s %s LIMIT $%d OFFSET $%d", sortBy, strings.ToUpper(order), argPos, argPos+1)
	args = append(args, limit, offset)

	rows, err := s.db.Query(listQuery, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query media"})
		return
	}
	defer rows.Close()

	var mediaList []models.Media
	for rows.Next() {
		var m models.Media
		var releaseDate sql.NullTime
		err := rows.Scan(
			&m.ID, &m.LibraryID, &m.Title, &m.Overview, &releaseDate, &m.PosterURL, &m.BackdropURL,
			&m.MediaType, &m.IMDBID, &m.TMDBID, &m.RatingAverage, &m.RatingCount,
			&m.DurationMinutes, &m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			continue
		}
		if releaseDate.Valid {
			m.ReleaseDate = &releaseDate.Time
		}
		mediaList = append(mediaList, m)
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery
	countArgs := args[:len(args)-2]
	if err := s.db.QueryRow(countQuery, countArgs...).Scan(&total); err != nil {
		total = len(mediaList)
	}

	c.JSON(http.StatusOK, MediaListResponse{
		Media: mediaList,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

func (s *Server) getMedia(c *gin.Context) {
	id := c.Param("id")
	mediaID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media ID"})
		return
	}

	var m models.Media
	var releaseDate sql.NullTime
	err = s.db.QueryRow(`
		SELECT id, library_id, title, overview, release_date, poster_url, backdrop_url,
		       media_type, imdb_id, tmdb_id, rating_average, rating_count,
		       duration_minutes, created_at, updated_at
		FROM media WHERE id = $1
	`, mediaID).Scan(
		&m.ID, &m.LibraryID, &m.Title, &m.Overview, &releaseDate, &m.PosterURL, &m.BackdropURL,
		&m.MediaType, &m.IMDBID, &m.TMDBID, &m.RatingAverage, &m.RatingCount,
		&m.DurationMinutes, &m.CreatedAt, &m.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Media not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if releaseDate.Valid {
		m.ReleaseDate = &releaseDate.Time
	}

	// Load genres
	rows, _ := s.db.Query(`
		SELECT g.id, g.name FROM genres g
		JOIN media_genres mg ON g.id = mg.genre_id
		WHERE mg.media_id = $1
	`, mediaID)
	defer rows.Close()
	for rows.Next() {
		var g models.Genre
		rows.Scan(&g.ID, &g.Name)
		m.Genres = append(m.Genres, g)
	}

	// Load tags
	rows, _ = s.db.Query(`
		SELECT t.id, t.name, t.color FROM tags t
		JOIN media_tags mt ON t.id = mt.tag_id
		WHERE mt.media_id = $1
	`, mediaID)
	defer rows.Close()
	for rows.Next() {
		var t models.Tag
		rows.Scan(&t.ID, &t.Name, &t.Color)
		m.Tags = append(m.Tags, t)
	}

	// Load files
	rows, _ = s.db.Query(`
		SELECT id, media_id, file_path, file_size, mime_type, quality, duration_seconds, created_at
		FROM media_files WHERE media_id = $1
	`, mediaID)
	defer rows.Close()
	for rows.Next() {
		var f models.MediaFile
		rows.Scan(&f.ID, &f.MediaID, &f.FilePath, &f.FileSize, &f.MimeType, &f.Quality, &f.DurationSeconds, &f.CreatedAt)
		m.Files = append(m.Files, f)
	}

	c.JSON(http.StatusOK, m)
}

func (s *Server) createMedia(c *gin.Context) {
	var m models.Media
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if m.LibraryID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "library_id is required"})
		return
	}

	m.ID = uuid.New()
	_, err := s.db.Exec(`
		INSERT INTO media (id, library_id, title, overview, release_date, poster_url, backdrop_url,
		                   media_type, imdb_id, tmdb_id, rating_average, rating_count, duration_minutes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, m.ID, m.LibraryID, m.Title, m.Overview, m.ReleaseDate, m.PosterURL, m.BackdropURL,
		m.MediaType, m.IMDBID, m.TMDBID, m.RatingAverage, m.RatingCount, m.DurationMinutes)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create media"})
		return
	}

	c.JSON(http.StatusCreated, m)
}

func (s *Server) updateMedia(c *gin.Context) {
	id := c.Param("id")
	mediaID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media ID"})
		return
	}

	var m models.Media
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err = s.db.Exec(`
		UPDATE media SET title = $1, overview = $2, release_date = $3, poster_url = $4,
		                backdrop_url = $5, rating_average = $6, duration_minutes = $7,
		                updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
	`, m.Title, m.Overview, m.ReleaseDate, m.PosterURL, m.BackdropURL,
		m.RatingAverage, m.DurationMinutes, mediaID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update media"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Media updated successfully"})
}

func (s *Server) deleteMedia(c *gin.Context) {
	id := c.Param("id")
	mediaID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media ID"})
		return
	}

	_, err = s.db.Exec("DELETE FROM media WHERE id = $1", mediaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete media"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Media deleted successfully"})
}

func (s *Server) streamMedia(c *gin.Context) {
	id := c.Param("id")
	mediaID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media ID"})
		return
	}

	var filePath string
	err = s.db.QueryRow(`
		SELECT file_path FROM media_files WHERE media_id = $1 ORDER BY created_at LIMIT 1
	`, mediaID).Scan(&filePath)

	if err == sql.ErrNoRows {
		// If no file record exists, try to construct path from media ID
		// This is a fallback for development
		filePath = filepath.Join(mediaID.String(), "video.mp4")
	}

	fullPath := filepath.Join(s.config.MediaPath, filePath)

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found on disk", "path": fullPath})
		return
	}

	// Set headers for streaming
	c.Header("Content-Type", "video/mp4")
	c.Header("Accept-Ranges", "bytes")

	// Support range requests for video seeking
	c.File(fullPath)
}

func (s *Server) listMovies(c *gin.Context) {
	c.Set("forced_media_type", "movie")
	s.listMedia(c)
}

func (s *Server) getMovie(c *gin.Context) {
	s.getMedia(c)
}

func (s *Server) listDocumentaries(c *gin.Context) {
	c.Set("forced_media_type", "documentary")
	s.listMedia(c)
}

func (s *Server) getDocumentary(c *gin.Context) {
	s.getMedia(c)
}

func (s *Server) searchMedia(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Search query required"})
		return
	}

	c.Set("search", query)
	s.listMedia(c)
}
