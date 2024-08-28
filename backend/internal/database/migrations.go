package database

import (
	"database/sql"
	"fmt"
)

func RunMigrations(db *sql.DB) error {
	migrations := []string{
		enableExtensions,
		createUsersTable,
		createProfilesTable,
		createLibrariesTable,
		createLibraryPathsTable,
		createLibraryJobsTable,
		createMediaTable,
		createMediaFilesTable,
		createTVSeriesTable,
		createTVSeasonsTable,
		createTVEpisodesTable,
		createWatchHistoryTable,
		createWatchlistTable,
		createTagsTable,
		createMediaTagsTable,
		createGenresTable,
		createMediaGenresTable,
		createRatingsTable,
		createParentalControlsTable,
		createAppSettingsTable,
		addLibraryMetadataSettingsColumn,
		createMediaAudioTracksTable,
		createMediaSubtitleTracksTable,
		alterTVMetadata,
		alterProfilesTable,
		createPlaybackStateTable,
		createHLSAssetsTable,
	}

	for i, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}

	return nil
}

const enableExtensions = `
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS pgcrypto;
`

const createUsersTable = `
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    is_admin BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`

const createProfilesTable = `
CREATE TABLE IF NOT EXISTS profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    avatar_url VARCHAR(500),
    is_child BOOLEAN DEFAULT FALSE,
    parental_rating_limit VARCHAR(10),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, name)
);
`

const createLibrariesTable = `
CREATE TABLE IF NOT EXISTS libraries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    library_type VARCHAR(50) NOT NULL CHECK (library_type IN ('movie', 'tv', 'music', 'photos', 'other')),
    language VARCHAR(10) DEFAULT 'en-US',
    scanner VARCHAR(100) DEFAULT 'goflix-default',
    agent VARCHAR(100) DEFAULT 'goflix-default',
    visibility JSONB DEFAULT '{}'::jsonb,
    advanced_settings JSONB DEFAULT '{}'::jsonb,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`

const createLibraryPathsTable = `
CREATE TABLE IF NOT EXISTS library_paths (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    library_id UUID NOT NULL REFERENCES libraries(id) ON DELETE CASCADE,
    path TEXT NOT NULL,
    priority INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(library_id, path)
);
`

const createLibraryJobsTable = `
CREATE TABLE IF NOT EXISTS library_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    library_id UUID NOT NULL REFERENCES libraries(id) ON DELETE CASCADE,
    job_type VARCHAR(50) NOT NULL CHECK (job_type IN ('scan', 'metadata', 'analyze')),
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    payload JSONB DEFAULT '{}'::jsonb,
    logs TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP
);
CREATE INDEX IF NOT EXISTS library_jobs_status_idx ON library_jobs (status);
`

const createMediaTable = `
CREATE TABLE IF NOT EXISTS media (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    library_id UUID REFERENCES libraries(id) ON DELETE SET NULL,
    title VARCHAR(500) NOT NULL,
    overview TEXT,
    release_date DATE,
    poster_url VARCHAR(500),
    backdrop_url VARCHAR(500),
    media_type VARCHAR(50) NOT NULL CHECK (media_type IN ('movie', 'tv_series', 'documentary', 'other')),
    imdb_id VARCHAR(50),
    tmdb_id INTEGER,
    rating_average DECIMAL(3,1),
    rating_count INTEGER DEFAULT 0,
    duration_minutes INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS media_library_idx ON media (library_id);
`

const createMediaFilesTable = `
CREATE TABLE IF NOT EXISTS media_files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    media_id UUID NOT NULL REFERENCES media(id) ON DELETE CASCADE,
    file_path VARCHAR(1000) NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    quality VARCHAR(50),
    duration_seconds INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(media_id, file_path)
);
CREATE UNIQUE INDEX IF NOT EXISTS media_files_path_idx ON media_files (file_path);
`

const alterTVMetadata = `
ALTER TABLE tv_series ADD COLUMN IF NOT EXISTS root_path TEXT;
ALTER TABLE tv_seasons ADD COLUMN IF NOT EXISTS folder_path TEXT;
ALTER TABLE tv_episodes ADD COLUMN IF NOT EXISTS file_path TEXT;
ALTER TABLE tv_episodes ADD COLUMN IF NOT EXISTS media_file_id UUID REFERENCES media_files(id);
CREATE UNIQUE INDEX IF NOT EXISTS tv_episodes_file_path_idx ON tv_episodes (file_path);
`

const createMediaAudioTracksTable = `
CREATE TABLE IF NOT EXISTS media_audio_tracks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    media_file_id UUID NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    language VARCHAR(10),
    codec VARCHAR(50),
    channels VARCHAR(20),
    bitrate INTEGER,
    default_track BOOLEAN DEFAULT FALSE,
    forced_track BOOLEAN DEFAULT FALSE,
    track_index INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS media_audio_tracks_file_idx ON media_audio_tracks (media_file_id);
`

const createMediaSubtitleTracksTable = `
CREATE TABLE IF NOT EXISTS media_subtitle_tracks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    media_file_id UUID NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    language VARCHAR(10),
    codec VARCHAR(50),
    default_track BOOLEAN DEFAULT FALSE,
    forced_track BOOLEAN DEFAULT FALSE,
    track_index INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS media_subtitle_tracks_file_idx ON media_subtitle_tracks (media_file_id);
`

const alterProfilesTable = `
ALTER TABLE profiles ADD COLUMN IF NOT EXISTS preferred_audio_language VARCHAR(10);
ALTER TABLE profiles ADD COLUMN IF NOT EXISTS preferred_subtitle_language VARCHAR(10);
`

const createPlaybackStateTable = `
CREATE TABLE IF NOT EXISTS playback_state (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    media_file_id UUID NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    current_time_seconds DECIMAL(10,2) DEFAULT 0,
    watched BOOLEAN DEFAULT FALSE,
    last_played_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, media_file_id)
);
CREATE INDEX IF NOT EXISTS playback_state_user_idx ON playback_state (user_id);
CREATE INDEX IF NOT EXISTS playback_state_media_file_idx ON playback_state (media_file_id);
CREATE INDEX IF NOT EXISTS playback_state_last_played_idx ON playback_state (last_played_at DESC);
`

const createHLSAssetsTable = `
CREATE TABLE IF NOT EXISTS hls_assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    media_file_id UUID NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    input_path VARCHAR(1000) NOT NULL,
    hls_root_path VARCHAR(1000) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'ready', 'failed')),
    duration_seconds INTEGER,
    video_codec VARCHAR(50),
    audio_codecs JSONB,
    subtitle_languages JSONB,
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(media_file_id)
);
CREATE INDEX IF NOT EXISTS hls_assets_media_file_idx ON hls_assets (media_file_id);
CREATE INDEX IF NOT EXISTS hls_assets_status_idx ON hls_assets (status);
`

const createAppSettingsTable = `
CREATE TABLE IF NOT EXISTS app_settings (
    key TEXT PRIMARY KEY,
    value JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`

const addLibraryMetadataSettingsColumn = `
ALTER TABLE libraries ADD COLUMN IF NOT EXISTS metadata_settings JSONB DEFAULT '{}'::jsonb;
`

const createTVSeriesTable = `
CREATE TABLE IF NOT EXISTS tv_series (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    media_id UUID NOT NULL REFERENCES media(id) ON DELETE CASCADE,
    total_seasons INTEGER DEFAULT 0,
    total_episodes INTEGER DEFAULT 0,
    status VARCHAR(50),
    first_air_date DATE,
    last_air_date DATE,
    UNIQUE(media_id)
);
`

const createTVSeasonsTable = `
CREATE TABLE IF NOT EXISTS tv_seasons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    series_id UUID NOT NULL REFERENCES tv_series(id) ON DELETE CASCADE,
    season_number INTEGER NOT NULL,
    title VARCHAR(500),
    overview TEXT,
    poster_url VARCHAR(500),
    air_date DATE,
    episode_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(series_id, season_number)
);
`

const createTVEpisodesTable = `
CREATE TABLE IF NOT EXISTS tv_episodes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    season_id UUID NOT NULL REFERENCES tv_seasons(id) ON DELETE CASCADE,
    episode_number INTEGER NOT NULL,
    title VARCHAR(500),
    overview TEXT,
    still_url VARCHAR(500),
    air_date DATE,
    duration_minutes INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(season_id, episode_number)
);
`

const createWatchHistoryTable = `
CREATE TABLE IF NOT EXISTS watch_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    media_id UUID REFERENCES media(id) ON DELETE CASCADE,
    episode_id UUID REFERENCES tv_episodes(id) ON DELETE CASCADE,
    watched_seconds INTEGER DEFAULT 0,
    total_seconds INTEGER,
    completed BOOLEAN DEFAULT FALSE,
    last_watched_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS watch_history_unique_idx ON watch_history(profile_id, COALESCE(media_id, '00000000-0000-0000-0000-000000000000'::uuid), COALESCE(episode_id, '00000000-0000-0000-0000-000000000000'::uuid));
`

const createWatchlistTable = `
CREATE TABLE IF NOT EXISTS watchlist (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    media_id UUID NOT NULL REFERENCES media(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(profile_id, media_id)
);
`

const createTagsTable = `
CREATE TABLE IF NOT EXISTS tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) UNIQUE NOT NULL,
    color VARCHAR(7),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`

const createMediaTagsTable = `
CREATE TABLE IF NOT EXISTS media_tags (
    media_id UUID NOT NULL REFERENCES media(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (media_id, tag_id)
);
`

const createGenresTable = `
CREATE TABLE IF NOT EXISTS genres (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`

const createMediaGenresTable = `
CREATE TABLE IF NOT EXISTS media_genres (
    media_id UUID NOT NULL REFERENCES media(id) ON DELETE CASCADE,
    genre_id UUID NOT NULL REFERENCES genres(id) ON DELETE CASCADE,
    PRIMARY KEY (media_id, genre_id)
);
`

const createRatingsTable = `
CREATE TABLE IF NOT EXISTS ratings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    media_id UUID NOT NULL REFERENCES media(id) ON DELETE CASCADE,
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    rating INTEGER CHECK (rating >= 1 AND rating <= 10),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(media_id, profile_id)
);
`

const createParentalControlsTable = `
CREATE TABLE IF NOT EXISTS parental_controls (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    max_rating VARCHAR(10),
    blocked_genres UUID[],
    blocked_media UUID[],
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(profile_id)
);
`
