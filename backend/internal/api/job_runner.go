package api

import (
	"database/sql"

	"io/fs"
	"mime"

	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/goflix/backend/internal/models"
	"github.com/google/uuid"
)

type jobRunner struct {
	server *Server
	quit   chan struct{}
}

var (
	videoExtensions = map[string]struct{}{
		".mp4": {}, ".mkv": {}, ".avi": {}, ".mov": {}, ".wmv": {},
		".flv": {}, ".m4v": {}, ".webm": {}, ".ts": {}, ".mpg": {},
	}
	musicExtensions = map[string]struct{}{
		".mp3": {}, ".flac": {}, ".aac": {}, ".wav": {}, ".m4a": {}, ".ogg": {}, ".opus": {},
	}
	photoExtensions = map[string]struct{}{
		".jpg": {}, ".jpeg": {}, ".png": {}, ".gif": {}, ".bmp": {}, ".heic": {}, ".webp": {},
	}
)

func (r *jobRunner) scanGenericLibrary(library *models.Library, logf func(string, ...interface{})) error {
	var totalFiles, newFiles int
	for _, libraryPath := range library.Paths {
		resolved := r.resolveLibraryPath(libraryPath.Path)
		info, err := os.Stat(resolved)
		if err != nil {
			logf("Skipping path %s: %v", resolved, err)
			continue
		}
		if !info.IsDir() {
			logf("Skipping path %s (not a directory)", resolved)
			continue
		}

		err = filepath.WalkDir(resolved, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				logf("Walk error at %s: %v", path, walkErr)
				return nil
			}
			if d.IsDir() {
				return nil
			}

			if !r.shouldIndexFile(library.LibraryType, path) {
				return nil
			}

			totalFiles++
			created, err := r.ensureMediaForFile(library, path)
			if err != nil {
				logf("Failed to index %s: %v", path, err)
				return nil
			}
			if created {
				newFiles++
				logf("Indexed %s", path)
			}
			return nil
		})
		if err != nil {
			logf("Path walk error %s: %v", resolved, err)
		}
	}

	logf("Scan summary: %d media files inspected, %d new items added", totalFiles, newFiles)
	return nil
}

func (r *jobRunner) ensureMediaForFile(library *models.Library, path string) (bool, error) {
	cleaned := filepath.Clean(path)
	relativePath := r.relativeFromMediaRoot(cleaned)
	var existingMediaID uuid.UUID
	err := r.server.db.QueryRow(`
		SELECT media_id FROM media_files WHERE file_path = $1
	`, relativePath).Scan(&existingMediaID)
	if err == nil {
		return false, nil
	}
	if err != sql.ErrNoRows {
		return false, err
	}

	title := r.guessTitleFromFilename(filepath.Base(cleaned))
	mediaType := r.mapLibraryMediaType(library.LibraryType)
	mediaID := uuid.New()
	if _, err := r.server.db.Exec(`
		INSERT INTO media (id, library_id, title, media_type, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
	`, mediaID, library.ID, title, mediaType); err != nil {
		return false, err
	}

	fileInfo, err := os.Stat(cleaned)
	var size sql.NullInt64
	if err == nil {
		size.Int64 = fileInfo.Size()
		size.Valid = true
	}
	mimeType := mime.TypeByExtension(strings.ToLower(filepath.Ext(cleaned)))
	var mimeValue sql.NullString
	if mimeType != "" {
		mimeValue.String = mimeType
		mimeValue.Valid = true
	}

	if _, err := r.server.db.Exec(`
		INSERT INTO media_files (id, media_id, file_path, file_size, mime_type, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`, uuid.New(), mediaID, relativePath, size, mimeValue); err != nil {
		return false, err
	}

	return true, nil
}

func (r *jobRunner) shouldIndexFile(libraryType, path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == "" {
		return false
	}

	switch libraryType {
	case "music":
		_, ok := musicExtensions[ext]
		return ok
	case "photos":
		_, ok := photoExtensions[ext]
		return ok
	default:
		_, ok := videoExtensions[ext]
		return ok
	}
}

func (r *jobRunner) resolveLibraryPath(path string) string {
	base := filepath.Clean(r.server.config.MediaPath)
	cleaned := filepath.Clean(path)

	if strings.HasPrefix(cleaned, base) {
		return cleaned
	}

	trimmed := strings.TrimPrefix(cleaned, "/")
	return filepath.Join(base, trimmed)
}

func (r *jobRunner) relativeFromMediaRoot(path string) string {
	base := filepath.Clean(r.server.config.MediaPath)
	cleaned := filepath.Clean(path)
	if strings.HasPrefix(cleaned, base) {
		if rel, err := filepath.Rel(base, cleaned); err == nil {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(strings.TrimPrefix(cleaned, "/"))
}

func (r *jobRunner) guessTitleFromFilename(name string) string {
	ext := filepath.Ext(name)
	title := strings.TrimSuffix(name, ext)
	title = strings.ReplaceAll(title, ".", " ")
	title = strings.ReplaceAll(title, "_", " ")
	title = strings.TrimSpace(title)
	if title == "" {
		return "Untitled"
	}
	return title
}

func (r *jobRunner) mapLibraryMediaType(libraryType string) string {
	switch libraryType {
	case "movie":
		return "movie"
	case "tv":
		return "tv_series"
	case "documentary":
		return "documentary"
	default:
		return "other"
	}
}

func extractYearFromPath(path string) *int {
	re := regexp.MustCompile(`\b(19|20)\d{2}\b`)
	matches := re.FindStringSubmatch(path)
	if len(matches) > 0 {
		if year, err := strconv.Atoi(matches[0]); err == nil {
			return &year
		}
	}
	return nil
}
