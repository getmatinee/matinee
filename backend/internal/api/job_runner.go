package api

import (
	"io/fs"

	"os"
	"path/filepath"

	"strings"

	"github.com/goflix/backend/internal/models"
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
	var totalFiles int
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
			logf("Found %s", path)
			return nil
		})
		if err != nil {
			logf("Path walk error %s: %v", resolved, err)
		}
	}

	logf("Scan summary: %d media files inspected", totalFiles)
	return nil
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
