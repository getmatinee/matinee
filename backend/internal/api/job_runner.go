package api

import (
	"context"
	"database/sql"
	"encoding/xml"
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
	seasonDirPattern   = regexp.MustCompile(`(?i)(season|staffel)\s*([0-9]+)`)
	episodeFilePattern = regexp.MustCompile(`(?i)s(\d+)[\s\-.]?e(\d+)`)
)

type seasonNFO struct {
	XMLName      xml.Name `xml:"season"`
	Title        string   `xml:"title"`
	Plot         string   `xml:"plot"`
	Outline      string   `xml:"outline"`
	Year         string   `xml:"year"`
	Poster       string   `xml:"art>poster"`
	Premiered    string   `xml:"premiered"`
	ReleaseDate  string   `xml:"releasedate"`
	SeasonNumber string   `xml:"seasonnumber"`
}

type episodeNFO struct {
	XMLName       xml.Name    `xml:"episodedetails"`
	Title         string      `xml:"title"`
	OriginalTitle string      `xml:"originaltitle"`
	Plot          string      `xml:"plot"`
	Rating        string      `xml:"rating"`
	Season        string      `xml:"season"`
	Episode       string      `xml:"episode"`
	Aired         string      `xml:"aired"`
	Runtime       string      `xml:"runtime"`
	Poster        string      `xml:"art>poster"`
	ShowTitle     string      `xml:"showtitle"`
	FileInfo      fileInfoNFO `xml:"fileinfo"`
}

type fileInfoNFO struct {
	StreamDetails streamDetailsNFO `xml:"streamdetails"`
}

type streamDetailsNFO struct {
	Audio    []audioNFO    `xml:"audio"`
	Subtitle []subtitleNFO `xml:"subtitle"`
}

type audioNFO struct {
	Language string `xml:"language"`
	Codec    string `xml:"codec"`
	Channels string `xml:"channels"`
	Bitrate  string `xml:"bitrate"`
	Default  string `xml:"default"`
	Forced   string `xml:"forced"`
}

type subtitleNFO struct {
	Language string `xml:"language"`
	Codec    string `xml:"codec"`
	Default  string `xml:"default"`
	Forced   string `xml:"forced"`
}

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

	if strings.EqualFold(library.LibraryType, "tv") {
		return r.scanTVLibrary(library, logf)
	}
	return r.scanGenericLibrary(library, logf)
}

func (r *jobRunner) runMetadataRefreshJob(job *models.LibraryJob, logf func(string, ...interface{})) error {
	library, err := r.server.loadLibrary(job.LibraryID)
	if err != nil {
		return err
	}

	if strings.EqualFold(library.LibraryType, "tv") {
		return r.refreshTVLibraryMetadata(library, logf)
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

func (r *jobRunner) refreshTVLibraryMetadata(library *models.Library, logf func(string, ...interface{})) error {
	settings := r.getMetadataSettings(library)
	if len(settings.ProviderPriority) == 0 || (len(settings.ProviderPriority) == 1 && settings.ProviderPriority[0] == "local") {
		logf("Metadata refresh skipped: no external providers configured")
		return nil
	}

	rows, err := r.server.db.Query(`
		SELECT m.id, m.title, ts.root_path
		FROM media m
		JOIN tv_series ts ON ts.media_id = m.id
		WHERE m.library_id = $1 AND m.media_type = 'tv_series'
		ORDER BY m.created_at
	`, library.ID)
	if err != nil {
		return fmt.Errorf("failed to query TV series: %w", err)
	}
	defer rows.Close()

	refreshed := 0
	for rows.Next() {
		var mediaID uuid.UUID
		var title, rootPath string
		if err := rows.Scan(&mediaID, &title, &rootPath); err != nil {
			continue
		}

		// Resolve full path from media root
		fullPath := r.resolveMediaFilePath(rootPath)
		if fullPath == "" {
			logf("Skipping %s: path not found", title)
			continue
		}

		logf("Refreshing metadata for: %s", title)
		r.fetchAndApplyTVMetadata(library, mediaID, fullPath, title)
		refreshed++
	}

	logf("Metadata refresh complete: %d TV series refreshed", refreshed)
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

func (r *jobRunner) scanTVLibrary(library *models.Library, logf func(string, ...interface{})) error {
	totalShows := 0
	totalEpisodes := 0

	for _, libraryPath := range library.Paths {
		root := r.resolveLibraryPath(libraryPath.Path)
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			logf("Skipping TV root %s: %v", root, err)
			continue
		}

		entries, err := os.ReadDir(root)
		if err != nil {
			logf("Failed to read %s: %v", root, err)
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			showPath := filepath.Join(root, entry.Name())
			added, episodes, err := r.processTVShow(library, showPath, logf)
			if err != nil {
				logf("Failed to index show %s: %v", showPath, err)
				continue
			}
			if added {
				totalShows++
			}
			totalEpisodes += episodes
		}
	}

	logf("TV scan summary: %d shows processed, %d episodes indexed", totalShows, totalEpisodes)
	return nil
}

func (r *jobRunner) processTVShow(library *models.Library, showPath string, logf func(string, ...interface{})) (bool, int, error) {
	showTitle := filepath.Base(showPath)
	rootRel := r.relativeFromMediaRoot(showPath)

	var mediaID, seriesID uuid.UUID
	err := r.server.db.QueryRow(`
		SELECT m.id, ts.id
		FROM media m
		JOIN tv_series ts ON ts.media_id = m.id
		WHERE m.library_id = $1 AND ts.root_path = $2
	`, library.ID, rootRel).Scan(&mediaID, &seriesID)

	created := false
	if err == sql.ErrNoRows {
		mediaID = uuid.New()
		seriesID = uuid.New()
		if _, err := r.server.db.Exec(`
			INSERT INTO media (id, library_id, title, media_type, created_at, updated_at)
			VALUES ($1, $2, $3, 'tv_series', NOW(), NOW())
		`, mediaID, library.ID, showTitle); err != nil {
			return false, 0, err
		}

		if _, err := r.server.db.Exec(`
			INSERT INTO tv_series (id, media_id, total_seasons, total_episodes, root_path)
			VALUES ($1, $2, 0, 0, $3)
		`, seriesID, mediaID, rootRel); err != nil {
			return false, 0, err
		}
		created = true

		// Fetch metadata for new TV series
		r.fetchAndApplyTVMetadata(library, mediaID, showPath, showTitle)
	} else if err != nil {
		return false, 0, err
	}

	seasonEntries, err := os.ReadDir(showPath)
	if err != nil {
		return created, 0, err
	}

	totalEpisodes := 0
	totalSeasons := 0
	maxSeasonNumber := 0
	for _, entry := range seasonEntries {
		if !entry.IsDir() {
			continue
		}
		seasonPath := filepath.Join(showPath, entry.Name())
		seasonNumber := parseSeasonNumber(entry.Name())
		episodes, err := r.processTVSeason(library, seriesID, mediaID, showTitle, seasonNumber, seasonPath, logf)
		if err != nil {
			logf("Failed to index season %s: %v", seasonPath, err)
			continue
		}
		if episodes > 0 {
			totalSeasons++
			totalEpisodes += episodes
			if seasonNumber > maxSeasonNumber {
				maxSeasonNumber = seasonNumber
			}
		}
	}

	if totalEpisodes > 0 {
		_, _ = r.server.db.Exec(`
			UPDATE tv_series
			SET total_episodes = total_episodes + $2,
			    total_seasons = GREATEST(total_seasons, $3),
			    updated_at = NOW()
			WHERE id = $1
		`, seriesID, totalEpisodes, maxSeasonNumber)
	}

	return created, totalEpisodes, nil
}

func (r *jobRunner) processTVSeason(library *models.Library, seriesID, mediaID uuid.UUID, _ string, seasonNumber int, seasonPath string, logf func(string, ...interface{})) (int, error) {
	folderRel := r.relativeFromMediaRoot(seasonPath)

	var seasonID uuid.UUID
	err := r.server.db.QueryRow(`
		SELECT id FROM tv_seasons WHERE series_id = $1 AND season_number = $2
	`, seriesID, seasonNumber).Scan(&seasonID)
	if err == sql.ErrNoRows {
		seasonID = uuid.New()
		if _, err := r.server.db.Exec(`
			INSERT INTO tv_seasons (id, series_id, season_number, folder_path, created_at)
			VALUES ($1, $2, $3, $4, NOW())
		`, seasonID, seriesID, seasonNumber, folderRel); err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	}

	seasonMeta, err := r.loadSeasonMetadata(seasonPath)
	if err == nil && seasonMeta != nil {
		posterURL := r.assetURLFromPath(seasonPath, seasonMeta.Poster)
		_, _ = r.server.db.Exec(`
			UPDATE tv_seasons
			SET title = COALESCE($2, title),
			    overview = COALESCE($3, overview),
			    poster_url = COALESCE($4, poster_url),
			    air_date = COALESCE($5, air_date),
			    updated_at = NOW()
			WHERE id = $1
		`, seasonID, nullIfEmpty(seasonMeta.Title), nullIfEmpty(firstNonEmpty(seasonMeta.Plot, seasonMeta.Outline)), posterURL, parseDate(seasonMeta.Premiered))

		// Update series poster if missing
		if posterURL != nil {
			_, _ = r.server.db.Exec(`
				UPDATE media SET poster_url = COALESCE(poster_url, $2) WHERE id = $1
			`, mediaID, posterURL)
		}
	} else if errors.Is(err, os.ErrNotExist) && r.server.config.WriteNFO {
		_ = r.writeSeasonNFO(seasonPath, seasonNumber)
	}

	entries, err := os.ReadDir(seasonPath)
	if err != nil {
		return 0, err
	}

	newEpisodes := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.EqualFold(entry.Name(), "season.nfo") {
			continue
		}
		fullPath := filepath.Join(seasonPath, entry.Name())
		if !r.shouldIndexFile("tv", fullPath) {
			continue
		}
		added, err := r.processTVEpisode(library, mediaID, seasonID, seasonNumber, fullPath, logf)
		if err != nil {
			logf("Failed episode %s: %v", fullPath, err)
			continue
		}
		if added {
			newEpisodes++
		}
	}

	if newEpisodes > 0 {
		_, _ = r.server.db.Exec(`
			UPDATE tv_seasons
			SET episode_count = episode_count + $2,
			    updated_at = NOW()
			WHERE id = $1
		`, seasonID, newEpisodes)
	}

	return newEpisodes, nil
}

func (r *jobRunner) processTVEpisode(library *models.Library, seriesMediaID, seasonID uuid.UUID, seasonNumber int, episodePath string, logf func(string, ...interface{})) (bool, error) {
	episodeNFOPath := strings.TrimSuffix(episodePath, filepath.Ext(episodePath)) + ".nfo"
	meta, err := r.loadEpisodeMetadata(episodeNFOPath)
	if errors.Is(err, os.ErrNotExist) && r.server.config.WriteNFO {
		if writeErr := r.writeEpisodeNFO(episodeNFOPath, seasonNumber, episodePath); writeErr == nil {
			meta, _ = r.loadEpisodeMetadata(episodeNFOPath)
		}
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		logf("Invalid episode nfo %s: %v", episodeNFOPath, err)
	}

	episodeNumber := parseEpisodeNumber(meta, episodePath)
	if episodeNumber == 0 {
		return false, fmt.Errorf("unable to determine episode number for %s", episodePath)
	}

	title := guessEpisodeTitle(meta, episodePath)
	overview := firstNonEmpty(meta.Plot, "")
	stillURL := r.assetURLFromPath(filepath.Dir(episodePath), meta.Poster)
	airDate := parseDate(meta.Aired)
	durationMinutes := parseIntSafe(meta.Runtime)

	// If metadata is missing or incomplete, try fetching from external providers
	if (title == "" || overview == "" || stillURL == nil) && library != nil {
		// Get series TMDB ID to fetch episode metadata
		var tmdbID sql.NullInt64
		err := r.server.db.QueryRow(`
			SELECT m.tmdb_id FROM media m WHERE m.id = $1
		`, seriesMediaID).Scan(&tmdbID)
		if err == nil && tmdbID.Valid {
			settings := r.getMetadataSettings(library)
			if len(settings.ProviderPriority) > 0 && settings.ProviderPriority[0] != "local" {
				fetcher := metadata.NewMetadataFetcher(settings)
				episodeDetails, err := fetcher.FetchEpisodeMetadata(strconv.FormatInt(tmdbID.Int64, 10), seasonNumber, episodeNumber)
				if err == nil {
					// Use fetched metadata to fill in missing fields
					if title == "" && episodeDetails.Name != "" {
						title = episodeDetails.Name
					}
					if overview == "" && episodeDetails.Overview != "" {
						overview = episodeDetails.Overview
					}
					if stillURL == nil && episodeDetails.StillURL != nil {
						// Download episode still image if enabled
						settings := r.getMetadataSettings(library)
						if settings.WriteImages {
							fetcher := metadata.NewMetadataFetcher(settings)
							imagePath := fetcher.GetImagePath(episodePath, "still", settings.StoreMode, settings.CachePath)
							if err := fetcher.DownloadImage(*episodeDetails.StillURL, imagePath); err == nil {
								stillURL = r.assetURLFromPath(filepath.Dir(episodePath), imagePath)
							}
						} else {
							// Just use the URL directly if not downloading
							stillURL = episodeDetails.StillURL
						}
					}
					if !airDate.Valid && episodeDetails.AirDate != nil {
						airDate = sql.NullTime{Time: *episodeDetails.AirDate, Valid: true}
					}
					if durationMinutes == 0 && episodeDetails.Runtime != nil {
						durationMinutes = *episodeDetails.Runtime
					}
				}
			}
		}
	}
	relativeFilePath := r.relativeFromMediaRoot(episodePath)

	mediaFileID, err := r.ensureSeriesMediaFile(seriesMediaID, episodePath)
	if err != nil {
		return false, err
	}
	r.updateMediaTracks(mediaFileID, meta)

	var episodeID uuid.UUID
	err = r.server.db.QueryRow(`
		SELECT id FROM tv_episodes WHERE season_id = $1 AND episode_number = $2
	`, seasonID, episodeNumber).Scan(&episodeID)

	added := false
	switch err {
	case sql.ErrNoRows:
		episodeID = uuid.New()
		_, err = r.server.db.Exec(`
			INSERT INTO tv_episodes (
				id, season_id, episode_number, title, overview, still_url,
				air_date, duration_minutes, file_path, media_file_id, created_at
			) VALUES (
				$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NOW()
			)
		`, episodeID, seasonID, episodeNumber, title, overview, stillURL, airDate, nullableInt(durationMinutes), relativeFilePath, mediaFileID)
		if err != nil {
			return false, err
		}
		added = true
	case nil:
		_, err = r.server.db.Exec(`
			UPDATE tv_episodes
			SET title = $2,
			    overview = $3,
			    still_url = COALESCE($4, still_url),
			    air_date = COALESCE($5, air_date),
			    duration_minutes = COALESCE($6, duration_minutes),
			    file_path = $7,
			    media_file_id = $8,
			    updated_at = NOW()
			WHERE id = $1
		`, episodeID, title, overview, stillURL, airDate, nullableInt(durationMinutes), relativeFilePath, mediaFileID)
		if err != nil {
			return false, err
		}
	default:
		return false, err
	}

	return added, nil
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

func parseIntSafe(value string) int {
	if value == "" {
		return 0
	}
	if n, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
		return n
	}
	return 0
}

func stringPtr(v string) *string {
	if v == "" {
		return nil
	}
	clean := strings.TrimSpace(v)
	if clean == "" {
		return nil
	}
	return &clean
}

func parseSeasonNumber(name string) int {
	if matches := seasonDirPattern.FindStringSubmatch(name); len(matches) == 3 {
		return parseIntSafe(matches[2])
	}
	if matches := episodeFilePattern.FindStringSubmatch(name); len(matches) == 3 {
		return parseIntSafe(matches[1])
	}
	return parseIntSafe(strings.TrimLeftFunc(name, func(r rune) bool { return !('0' <= r && r <= '9') }))
}

func parseEpisodeNumber(meta *episodeNFO, filename string) int {
	if meta != nil && meta.Episode != "" {
		if n := parseIntSafe(meta.Episode); n > 0 {
			return n
		}
	}
	if matches := episodeFilePattern.FindStringSubmatch(filename); len(matches) == 3 {
		return parseIntSafe(matches[2])
	}
	return 0
}

func guessEpisodeTitle(meta *episodeNFO, filename string) string {
	if meta != nil && meta.Title != "" {
		return meta.Title
	}
	base := filepath.Base(filename)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func nullIfEmpty(value string) sql.NullString {
	value = strings.TrimSpace(value)
	if value == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

func nullableInt(value int) sql.NullInt32 {
	if value <= 0 {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: int32(value), Valid: true}
}

func parseBoolString(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "y":
		return true
	default:
		return false
	}
}

func nullableInt64FromString(value string) sql.NullInt64 {
	value = strings.TrimSpace(value)
	if value == "" {
		return sql.NullInt64{}
	}
	if n, err := strconv.Atoi(value); err == nil {
		return sql.NullInt64{Int64: int64(n), Valid: true}
	}
	return sql.NullInt64{}
}

func (r *jobRunner) updateMediaTracks(mediaFileID uuid.UUID, meta *episodeNFO) {
	tx, err := r.server.db.Begin()
	if err != nil {
		r.server.logDebug("tracks: begin tx failed: %v", err)
		return
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM media_audio_tracks WHERE media_file_id = $1`, mediaFileID); err != nil {
		r.server.logDebug("tracks: clear audio failed: %v", err)
		return
	}
	if _, err := tx.Exec(`DELETE FROM media_subtitle_tracks WHERE media_file_id = $1`, mediaFileID); err != nil {
		r.server.logDebug("tracks: clear subtitle failed: %v", err)
		return
	}

	if meta != nil {
		for idx, audio := range meta.FileInfo.StreamDetails.Audio {
			_, err := tx.Exec(`
				INSERT INTO media_audio_tracks
					(id, media_file_id, language, codec, channels, bitrate, default_track, forced_track, track_index, created_at)
				VALUES
					($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
			`,
				uuid.New(),
				mediaFileID,
				nullIfEmpty(audio.Language),
				nullIfEmpty(audio.Codec),
				nullIfEmpty(audio.Channels),
				nullableInt64FromString(audio.Bitrate),
				parseBoolString(audio.Default),
				parseBoolString(audio.Forced),
				idx,
			)
			if err != nil {
				r.server.logDebug("tracks: insert audio failed: %v", err)
			}
		}
		for idx, sub := range meta.FileInfo.StreamDetails.Subtitle {
			_, err := tx.Exec(`
				INSERT INTO media_subtitle_tracks
					(id, media_file_id, language, codec, default_track, forced_track, track_index, created_at)
				VALUES
					($1,$2,$3,$4,$5,$6,$7,NOW())
			`,
				uuid.New(),
				mediaFileID,
				nullIfEmpty(sub.Language),
				nullIfEmpty(sub.Codec),
				parseBoolString(sub.Default),
				parseBoolString(sub.Forced),
				idx,
			)
			if err != nil {
				r.server.logDebug("tracks: insert subtitle failed: %v", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		r.server.logDebug("tracks: commit failed: %v", err)
	}
}

func parseDate(value string) sql.NullTime {
	value = strings.TrimSpace(value)
	if value == "" {
		return sql.NullTime{}
	}
	layouts := []string{"2006-01-02", "2006-01-02 15:04:05"}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return sql.NullTime{Time: t, Valid: true}
		}
	}
	return sql.NullTime{}
}

func (r *jobRunner) ensureSeriesMediaFile(mediaID uuid.UUID, absolutePath string) (uuid.UUID, error) {
	relative := r.relativeFromMediaRoot(absolutePath)
	var existing uuid.UUID
	err := r.server.db.QueryRow(`
		SELECT id FROM media_files WHERE file_path = $1
	`, relative).Scan(&existing)
	if err == nil {
		return existing, nil
	}
	if err != sql.ErrNoRows {
		return uuid.Nil, err
	}

	info, err := os.Stat(absolutePath)
	if err != nil {
		return uuid.Nil, err
	}

	var size sql.NullInt64
	if info != nil {
		size.Int64 = info.Size()
		size.Valid = true
	}
	mimeType := mime.TypeByExtension(strings.ToLower(filepath.Ext(absolutePath)))
	var mimeValue sql.NullString
	if mimeType != "" {
		mimeValue.String = mimeType
		mimeValue.Valid = true
	}

	id := uuid.New()
	if _, err := r.server.db.Exec(`
		INSERT INTO media_files (id, media_id, file_path, file_size, mime_type, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`, id, mediaID, relative, size, mimeValue); err != nil {
		return uuid.Nil, err
	}

	return id, nil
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

func (r *jobRunner) loadSeasonMetadata(seasonPath string) (*seasonNFO, error) {
	nfoPath := filepath.Join(seasonPath, "season.nfo")
	data, err := os.ReadFile(nfoPath)
	if err != nil {
		return nil, err
	}
	var meta seasonNFO
	if err := xml.Unmarshal(data, &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

func (r *jobRunner) writeSeasonNFO(seasonPath string, seasonNumber int) error {
	nfoPath := filepath.Join(seasonPath, "season.nfo")
	meta := seasonNFO{
		Title:        fmt.Sprintf("Season %d", seasonNumber),
		SeasonNumber: strconv.Itoa(seasonNumber),
	}
	bytes, err := xml.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	content := append([]byte(xml.Header), bytes...)
	return os.WriteFile(nfoPath, content, 0o644)
}

func (r *jobRunner) loadEpisodeMetadata(path string) (*episodeNFO, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var meta episodeNFO
	if err := xml.Unmarshal(data, &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

func (r *jobRunner) writeEpisodeNFO(path string, seasonNumber int, episodePath string) error {
	episodeNumber := parseEpisodeNumber(nil, episodePath)
	meta := episodeNFO{
		Title:  guessEpisodeTitle(nil, episodePath),
		Season: strconv.Itoa(seasonNumber),
		Episode: func() string {
			if episodeNumber > 0 {
				return strconv.Itoa(episodeNumber)
			}
			return ""
		}(),
	}
	bytes, err := xml.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	content := append([]byte(xml.Header), bytes...)
	return os.WriteFile(path, content, 0o644)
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

func (r *jobRunner) fetchAndApplyTVMetadata(library *models.Library, mediaID uuid.UUID, showPath, title string) {
	settings := r.getMetadataSettings(library)
	if len(settings.ProviderPriority) == 0 || (len(settings.ProviderPriority) == 1 && settings.ProviderPriority[0] == "local") {
		return
	}

	fetcher := metadata.NewMetadataFetcher(settings)
	year := extractYearFromPath(showPath)
	details, err := fetcher.FetchTVMetadata(title, year)
	if err != nil {
		r.server.logDebug("Failed to fetch TV metadata for %s: %v", title, err)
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
	if details.FirstAirDate != nil {
		updates = append(updates, fmt.Sprintf("release_date = $%d", argPos))
		args = append(args, details.FirstAirDate)
		argPos++
	}
	if details.Rating != nil {
		updates = append(updates, fmt.Sprintf("rating_average = $%d", argPos))
		args = append(args, *details.Rating)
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
		imagePath := fetcher.GetImagePath(showPath, "poster", settings.StoreMode, settings.CachePath)
		if err := fetcher.DownloadImage(*details.PosterURL, imagePath); err == nil {
			posterURL := r.assetURLFromPath(filepath.Dir(showPath), imagePath)
			if posterURL != nil {
				_, _ = r.server.db.Exec("UPDATE media SET poster_url = $1 WHERE id = $2", *posterURL, mediaID)
			}
		}
	}
	if settings.WriteImages && details.BackdropURL != nil {
		imagePath := fetcher.GetImagePath(showPath, "backdrop", settings.StoreMode, settings.CachePath)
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
