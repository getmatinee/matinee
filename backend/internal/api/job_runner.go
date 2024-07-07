package api

import (
	"context"
	"database/sql"

	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/goflix/backend/internal/metadata"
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

func newJobRunner(server *Server) *jobRunner {
	return &jobRunner{
		server: server,
		quit:   make(chan struct{}),
	}
}

func (r *jobRunner) start() {
	go r.loop()
}

func (r *jobRunner) loop() {
	for {
		select {
		case <-r.quit:
			return
		default:
		}

		job, err := r.claimNextJob(context.Background())
		if err != nil {
			r.server.logDebug("job runner: %v", err)
			time.Sleep(time.Second)
			continue
		}

		if job == nil {
			select {
			case <-r.quit:
				return
			case <-time.After(2 * time.Second):
			}
			continue
		}

		r.processJob(job)
	}
}

func (r *jobRunner) claimNextJob(ctx context.Context) (*models.LibraryJob, error) {
	tx, err := r.server.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	row := tx.QueryRowContext(ctx, `
		SELECT id, library_id, job_type, status, payload, logs, created_at, updated_at, started_at, completed_at
		FROM library_jobs
		WHERE status = 'pending'
		ORDER BY created_at
		FOR UPDATE SKIP LOCKED
		LIMIT 1
	`)

	job := &models.LibraryJob{}
	var payload []byte
	var logs sql.NullString
	var startedAt, completedAt sql.NullTime
	err = row.Scan(
		&job.ID,
		&job.LibraryID,
		&job.JobType,
		&job.Status,
		&payload,
		&logs,
		&job.CreatedAt,
		&job.UpdatedAt,
		&startedAt,
		&completedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	job.Payload = safeJSONMap(payload)
	if logs.Valid {
		logValue := logs.String
		job.Logs = &logValue
	}
	if startedAt.Valid {
		ts := startedAt.Time
		job.StartedAt = &ts
	}
	if completedAt.Valid {
		ts := completedAt.Time
		job.CompletedAt = &ts
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE library_jobs
		SET status = 'running', started_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`, job.ID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return job, nil
}

func (r *jobRunner) processJob(job *models.LibraryJob) {
	builder := &strings.Builder{}
	writeLog := func(format string, args ...interface{}) {
		builder.WriteString(time.Now().UTC().Format(time.RFC3339))
		builder.WriteString(" - ")
		builder.WriteString(fmt.Sprintf(format, args...))
		builder.WriteRune('\n')
	}

	var jobErr error
	switch job.JobType {
	case "scan":
		writeLog("Starting scan for library %s", job.LibraryID.String())
		jobErr = r.runScanJob(job, writeLog)
	case "metadata_refresh":
		writeLog("Starting metadata refresh for library %s", job.LibraryID.String())
		jobErr = r.runMetadataRefreshJob(job, writeLog)
	default:
		jobErr = fmt.Errorf("unsupported job type: %s", job.JobType)
	}

	status := "completed"
	if jobErr != nil {
		status = "failed"
		writeLog("Job failed: %v", jobErr)
	} else {
		writeLog("Job completed successfully")
	}

	if _, err := r.server.db.Exec(`
		UPDATE library_jobs
		SET status = $2, updated_at = NOW(), completed_at = NOW(), logs = $3
		WHERE id = $1
	`, job.ID, status, builder.String()); err != nil {
		r.server.logDebug("job runner: failed to update job status: %v", err)
	}
}

func (r *jobRunner) runScanJob(job *models.LibraryJob, logf func(string, ...interface{})) error {
	library, err := r.server.loadLibrary(job.LibraryID)
	if err != nil {
		return err
	}
	if len(library.Paths) == 0 {
		return errors.New("library has no content paths")
	}

	return r.scanGenericLibrary(library, logf)
}

func (r *jobRunner) runMetadataRefreshJob(job *models.LibraryJob, logf func(string, ...interface{})) error {
	library, err := r.server.loadLibrary(job.LibraryID)
	if err != nil {
		return err
	}

	return r.refreshGenericLibraryMetadata(library, logf)
}

func (r *jobRunner) refreshGenericLibraryMetadata(library *models.Library, logf func(string, ...interface{})) error {
	settings := r.getMetadataSettings(library)
	if len(settings.ProviderPriority) == 0 || (len(settings.ProviderPriority) == 1 && settings.ProviderPriority[0] == "local") {
		logf("Metadata refresh skipped: no external providers configured")
		return nil
	}

	rows, err := r.server.db.Query(`
		SELECT m.id, m.title, mf.file_path
		FROM media m
		JOIN media_files mf ON mf.media_id = m.id
		WHERE m.library_id = $1 AND m.media_type = 'movie'
		ORDER BY m.created_at
	`, library.ID)
	if err != nil {
		return fmt.Errorf("failed to query media: %w", err)
	}
	defer rows.Close()

	refreshed := 0
	for rows.Next() {
		var mediaID uuid.UUID
		var title, filePath string
		if err := rows.Scan(&mediaID, &title, &filePath); err != nil {
			continue
		}

		// Resolve full path from media root
		fullPath := r.resolveMediaFilePath(filePath)
		if fullPath == "" {
			logf("Skipping %s: file not found", title)
			continue
		}

		logf("Refreshing metadata for: %s", title)
		r.fetchAndApplyMovieMetadata(library, mediaID, fullPath, title)
		refreshed++
	}

	logf("Metadata refresh complete: %d movies refreshed", refreshed)
	return nil
}

func (r *jobRunner) resolveMediaFilePath(relativePath string) string {
	if relativePath == "" {
		return ""
	}
	// Use existing resolveLibraryPath logic which handles both absolute and relative paths
	return r.resolveLibraryPath(relativePath)
}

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

	// Fetch metadata if enabled
	if mediaType == "movie" {
		r.fetchAndApplyMovieMetadata(library, mediaID, cleaned, title)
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

func (r *jobRunner) assetURLFromPath(baseDir, candidate string) *string {
	candidate = strings.TrimSpace(candidate)
	if candidate == "" {
		return nil
	}
	full := candidate
	if !filepath.IsAbs(candidate) {
		full = filepath.Join(baseDir, candidate)
	}
	full = filepath.Clean(full)
	if _, err := os.Stat(full); err != nil {
		return nil
	}
	base := filepath.Clean(r.server.config.MediaPath)
	if !strings.HasPrefix(full, base) {
		return nil
	}
	relative := r.relativeFromMediaRoot(full)
	if relative == "" {
		return nil
	}
	encoded := url.QueryEscape(relative)
	value := "/api/assets?path=" + encoded
	return &value
}

func (r *jobRunner) getMetadataSettings(library *models.Library) models.MetadataSettings {
	base := r.server.currentMetadataSettings()
	if library.MetadataSettings != nil {
		return mergeMetadataSettings(base, library.MetadataSettings)
	}
	return base
}

func (r *jobRunner) fetchAndApplyMovieMetadata(library *models.Library, mediaID uuid.UUID, filePath, title string) {
	settings := r.getMetadataSettings(library)
	if len(settings.ProviderPriority) == 0 || (len(settings.ProviderPriority) == 1 && settings.ProviderPriority[0] == "local") {
		return
	}

	fetcher := metadata.NewMetadataFetcher(settings)
	year := extractYearFromPath(filePath)
	details, err := fetcher.FetchMovieMetadata(title, year)
	if err != nil {
		r.server.logDebug("Failed to fetch movie metadata for %s: %v", title, err)
		return
	}

	updates := []string{}
	args := []interface{}{mediaID}
	argPos := 2

	if details.Overview != "" {
		updates = append(updates, fmt.Sprintf("overview = $%d", argPos))
		args = append(args, details.Overview)
		argPos++
	}
	if details.ReleaseDate != nil {
		updates = append(updates, fmt.Sprintf("release_date = $%d", argPos))
		args = append(args, details.ReleaseDate)
		argPos++
	}
	if details.Rating != nil {
		updates = append(updates, fmt.Sprintf("rating_average = $%d", argPos))
		args = append(args, *details.Rating)
		argPos++
	}
	if details.Runtime != nil {
		updates = append(updates, fmt.Sprintf("duration_minutes = $%d", argPos))
		args = append(args, *details.Runtime)
		argPos++
	}
	if details.IMDBID != nil {
		updates = append(updates, fmt.Sprintf("imdb_id = $%d", argPos))
		args = append(args, *details.IMDBID)
		argPos++
	}
	if details.ID != "" {
		if tmdbID, err := strconv.Atoi(details.ID); err == nil {
			updates = append(updates, fmt.Sprintf("tmdb_id = $%d", argPos))
			args = append(args, tmdbID)
			argPos++
		}
	}

	if len(updates) > 0 {
		query := fmt.Sprintf("UPDATE media SET %s, updated_at = NOW() WHERE id = $1", strings.Join(updates, ", "))
		_, _ = r.server.db.Exec(query, args...)
	}

	if settings.WriteImages && details.PosterURL != nil {
		imagePath := fetcher.GetImagePath(filePath, "poster", settings.StoreMode, settings.CachePath)
		if err := fetcher.DownloadImage(*details.PosterURL, imagePath); err == nil {
			posterURL := r.assetURLFromPath(filepath.Dir(filePath), imagePath)
			if posterURL != nil {
				_, _ = r.server.db.Exec("UPDATE media SET poster_url = $1 WHERE id = $2", *posterURL, mediaID)
			}
		}
	}
	if settings.WriteImages && details.BackdropURL != nil {
		imagePath := fetcher.GetImagePath(filePath, "backdrop", settings.StoreMode, settings.CachePath)
		_ = fetcher.DownloadImage(*details.BackdropURL, imagePath)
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
