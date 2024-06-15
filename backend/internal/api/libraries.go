package api

import (
	"database/sql"
	"encoding/json"

	"net/http"
	"os"
	"path/filepath"

	"strings"

	"github.com/gin-gonic/gin"
	"github.com/goflix/backend/internal/models"
	"github.com/google/uuid"
)

type LibraryRequest struct {
	Name             string                          `json:"name" binding:"required"`
	LibraryType      string                          `json:"library_type" binding:"required"`
	Language         string                          `json:"language"`
	Paths            []string                        `json:"paths"`
	Scanner          string                          `json:"scanner"`
	Agent            string                          `json:"agent"`
	Visibility       map[string]any                  `json:"visibility"`
	AdvancedSettings map[string]any                  `json:"advanced_settings"`
	MetadataSettings *models.MetadataLibrarySettings `json:"metadata_settings"`
}

type LibraryPathsRequest struct {
	Paths []struct {
		Path     string `json:"path" binding:"required"`
		Priority int    `json:"priority"`
	} `json:"paths" binding:"required"`
}

func (s *Server) listLibraries(c *gin.Context) {
	rows, err := s.db.Query(`
		SELECT id, name, library_type, language, scanner, agent, visibility, advanced_settings, metadata_settings, created_by, created_at, updated_at
		FROM libraries ORDER BY created_at
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query libraries"})
		return
	}
	defer rows.Close()

	var libraries []models.Library
	for rows.Next() {
		var lib models.Library
		var visibility, advancedSettings, metadataSettings []byte
		err := rows.Scan(
			&lib.ID, &lib.Name, &lib.LibraryType, &lib.Language, &lib.Scanner, &lib.Agent,
			&visibility, &advancedSettings, &metadataSettings, &lib.CreatedBy, &lib.CreatedAt, &lib.UpdatedAt,
		)
		if err != nil {
			continue
		}
		lib.Visibility = safeJSONMap(visibility)
		lib.AdvancedSettings = safeJSONMap(advancedSettings)
		lib.MetadataSettings = parseMetadataSettings(metadataSettings)
		lib.Paths = s.fetchLibraryPaths(lib.ID)
		libraries = append(libraries, lib)
	}

	c.JSON(http.StatusOK, libraries)
}

func (s *Server) getLibrary(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid library ID"})
		return
	}

	var lib models.Library
	var visibility, advancedSettings, metadataSettings []byte
	err = s.db.QueryRow(`
		SELECT id, name, library_type, language, scanner, agent, visibility, advanced_settings, metadata_settings, created_by, created_at, updated_at
		FROM libraries WHERE id = $1
	`, id).Scan(
		&lib.ID, &lib.Name, &lib.LibraryType, &lib.Language, &lib.Scanner, &lib.Agent,
		&visibility, &advancedSettings, &metadataSettings, &lib.CreatedBy, &lib.CreatedAt, &lib.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Library not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load library"})
		return
	}

	lib.Visibility = safeJSONMap(visibility)
	lib.AdvancedSettings = safeJSONMap(advancedSettings)
	lib.MetadataSettings = parseMetadataSettings(metadataSettings)
	lib.Paths = s.fetchLibraryPaths(lib.ID)

	c.JSON(http.StatusOK, lib)
}

func (s *Server) createLibrary(c *gin.Context) {
	var req LibraryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	libraryID := uuid.New()
	userID := uuid.Nil
	if idStr, ok := c.Get("user_id"); ok {
		if uid, err := uuid.Parse(idStr.(string)); err == nil {
			userID = uid
		}
	}

	if req.Language == "" {
		req.Language = "en-US"
	}
	if req.Scanner == "" {
		req.Scanner = "goflix-default"
	}
	if req.Agent == "" {
		req.Agent = "goflix-default"
	}

	visibilityJSON := mapToJSON(req.Visibility)
	advancedJSON := mapToJSON(req.AdvancedSettings)
	metadataJSON := metadataSettingsToJSON(req.MetadataSettings)

	_, err := s.db.Exec(`
		INSERT INTO libraries (id, name, library_type, language, scanner, agent, visibility, advanced_settings, metadata_settings, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`, libraryID, req.Name, req.LibraryType, req.Language, req.Scanner, req.Agent, visibilityJSON, advancedJSON, metadataJSON, nullableUUID(userID))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create library"})
		return
	}

	if len(req.Paths) > 0 {
		s.insertLibraryPaths(libraryID, req.Paths)
	}

	lib, _ := s.loadLibrary(libraryID)
	c.JSON(http.StatusCreated, lib)
}

func (s *Server) updateLibrary(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid library ID"})
		return
	}

	var req LibraryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	visibilityJSON := mapToJSON(req.Visibility)
	advancedJSON := mapToJSON(req.AdvancedSettings)

	metadataJSON := metadataSettingsToJSON(req.MetadataSettings)

	_, err = s.db.Exec(`
		UPDATE libraries SET name = $1, language = $2, scanner = $3, agent = $4,
		visibility = $5, advanced_settings = $6, metadata_settings = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
	`, req.Name, req.Language, req.Scanner, req.Agent, visibilityJSON, advancedJSON, metadataJSON, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update library"})
		return
	}

	if len(req.Paths) > 0 {
		s.insertLibraryPaths(id, req.Paths)
	}

	lib, _ := s.loadLibrary(id)
	c.JSON(http.StatusOK, lib)
}

func (s *Server) deleteLibrary(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid library ID"})
		return
	}

	_, err = s.db.Exec("DELETE FROM libraries WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete library"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Library deleted"})
}

func (s *Server) updateLibraryPaths(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid library ID"})
		return
	}

	var req LibraryPathsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := s.db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update paths"})
		return
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM library_paths WHERE library_id = $1", id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear paths"})
		return
	}

	stmt, err := tx.Prepare("INSERT INTO library_paths (id, library_id, path, priority) VALUES ($1,$2,$3,$4)")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to prepare path insert"})
		return
	}
	defer stmt.Close()

	for _, path := range req.Paths {
		if strings.TrimSpace(path.Path) == "" {
			continue
		}
		if _, err := stmt.Exec(uuid.New(), id, path.Path, path.Priority); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert path"})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save paths"})
		return
	}

	lib, _ := s.loadLibrary(id)
	c.JSON(http.StatusOK, lib)
}

type directoryResponse struct {
	BasePath    string           `json:"base_path"`
	CurrentPath string           `json:"current_path"`
	ParentPath  *string          `json:"parent_path"`
	Entries     []directoryEntry `json:"entries"`
	Warnings    []string         `json:"warnings,omitempty"`
}

type directoryEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"is_dir"`
}

func (s *Server) browseMediaPaths(c *gin.Context) {
	base := filepath.Clean(s.config.MediaPath)
	if base == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "media path not configured"})
		return
	}
	cleanedBase := base
	baseName := filepath.Base(cleanedBase)

	pathParam := strings.TrimSpace(c.Query("path"))
	requested := cleanedBase
	originalPath := pathParam
	fallbackUsed := false

	if pathParam != "" && pathParam != "/" {
		cleanedParam := filepath.Clean(pathParam)

		// Allow either absolute paths rooted at MEDIA_PATH or relative paths
		switch {
		case strings.HasPrefix(cleanedParam, cleanedBase):
			requested = cleanedParam
		case strings.HasPrefix(cleanedParam, baseName):
			suffix := strings.TrimPrefix(cleanedParam, baseName)
			suffix = strings.TrimPrefix(suffix, string(os.PathSeparator))
			requested = filepath.Join(cleanedBase, suffix)
		case strings.Contains(cleanedParam, string(os.PathSeparator)+baseName+string(os.PathSeparator)):
			parts := strings.SplitN(cleanedParam, string(os.PathSeparator)+baseName+string(os.PathSeparator), 2)
			suffix := parts[len(parts)-1]
			requested = filepath.Join(cleanedBase, suffix)
		default:
			trimmed := strings.TrimPrefix(cleanedParam, "/")
			requested = filepath.Join(cleanedBase, trimmed)
		}
	}

	cleanedRequested := filepath.Clean(requested)

	if !strings.HasPrefix(cleanedRequested, cleanedBase) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid path"})
		return
	}

	info, err := os.Stat(cleanedRequested)
	if err != nil || !info.IsDir() {
		s.logDebug("browseMediaPaths: unable to access %q resolved=%q (err=%v), falling back to %q", originalPath, cleanedRequested, err, cleanedBase)
		cleanedRequested = cleanedBase
		fallbackUsed = true
		info, err = os.Stat(cleanedRequested)
		if err != nil || !info.IsDir() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "path not found"})
			return
		}
	}

	entries, err := os.ReadDir(cleanedRequested)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read directory"})
		return
	}

	var listing []directoryEntry
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		rel, _ := filepath.Rel(base, filepath.Join(cleanedRequested, entry.Name()))
		listing = append(listing, directoryEntry{
			Name:  entry.Name(),
			Path:  "/" + filepath.ToSlash(rel),
			IsDir: true,
		})
	}

	relCurrent, _ := filepath.Rel(base, cleanedRequested)
	currentPath := "/" + filepath.ToSlash(relCurrent)
	if currentPath == "/." {
		currentPath = "/"
	}

	var parentPath *string
	if cleanedRequested != base {
		parentDir := filepath.Dir(cleanedRequested)
		relParent, _ := filepath.Rel(base, parentDir)
		pp := "/" + filepath.ToSlash(relParent)
		if pp == "/." {
			pp = "/"
		}
		parentPath = &pp
	}

	resp := directoryResponse{
		BasePath:    base,
		CurrentPath: currentPath,
		ParentPath:  parentPath,
		Entries:     listing,
	}
	if fallbackUsed && originalPath != "" && originalPath != "/" {
		resp.Warnings = []string{"Requested path could not be read; showing media root instead."}
	}

	c.JSON(http.StatusOK, resp)
}

func (s *Server) loadLibrary(id uuid.UUID) (*models.Library, error) {
	var lib models.Library
	var visibility, advancedSettings []byte
	err := s.db.QueryRow(`
		SELECT id, name, library_type, language, scanner, agent, visibility, advanced_settings, created_by, created_at, updated_at
		FROM libraries WHERE id = $1
	`, id).Scan(
		&lib.ID, &lib.Name, &lib.LibraryType, &lib.Language, &lib.Scanner, &lib.Agent,
		&visibility, &advancedSettings, &lib.CreatedBy, &lib.CreatedAt, &lib.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	lib.Visibility = safeJSONMap(visibility)
	lib.AdvancedSettings = safeJSONMap(advancedSettings)
	lib.Paths = s.fetchLibraryPaths(id)
	return &lib, nil
}

func (s *Server) fetchLibraryPaths(id uuid.UUID) []models.LibraryPath {
	rows, err := s.db.Query(`
		SELECT id, library_id, path, priority, created_at
		FROM library_paths
		WHERE library_id = $1 ORDER BY priority DESC, created_at ASC
	`, id)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var paths []models.LibraryPath
	for rows.Next() {
		var lp models.LibraryPath
		if err := rows.Scan(&lp.ID, &lp.LibraryID, &lp.Path, &lp.Priority, &lp.CreatedAt); err != nil {
			continue
		}
		paths = append(paths, lp)
	}
	return paths
}

func safeJSONMap(data []byte) map[string]any {
	if len(data) == 0 {
		return map[string]any{}
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return map[string]any{}
	}
	return result
}

func mapToJSON(data map[string]any) []byte {
	if data == nil {
		return []byte("{}")
	}
	bytes, err := json.Marshal(data)
	if err != nil {
		return []byte("{}")
	}
	return bytes
}

func nullableUUID(id uuid.UUID) interface{} {
	if id == uuid.Nil {
		return nil
	}
	return id
}

func (s *Server) insertLibraryPaths(libraryID uuid.UUID, paths []string) {
	if len(paths) == 0 {
		return
	}
	for idx, path := range paths {
		trimmed := strings.TrimSpace(path)
		if trimmed == "" {
			continue
		}
		s.db.Exec(`
			INSERT INTO library_paths (id, library_id, path, priority)
			VALUES ($1,$2,$3,$4)
			ON CONFLICT (library_id, path) DO UPDATE SET priority = EXCLUDED.priority
		`, uuid.New(), libraryID, trimmed, len(paths)-idx)
	}
}

func parseMetadataSettings(data []byte) *models.MetadataLibrarySettings {
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	var settings models.MetadataLibrarySettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil
	}
	return &settings
}

func metadataSettingsToJSON(settings *models.MetadataLibrarySettings) []byte {
	if settings == nil {
		return []byte("{}")
	}
	data, err := json.Marshal(settings)
	if err != nil {
		return []byte("{}")
	}
	return data
}
