package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	IsAdmin      bool      `json:"is_admin"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Profile struct {
	ID                    uuid.UUID `json:"id"`
	UserID                uuid.UUID `json:"user_id"`
	Name                  string    `json:"name"`
	AvatarURL             *string   `json:"avatar_url"`
	IsChild               bool      `json:"is_child"`
	ParentalRatingLimit   *string   `json:"parental_rating_limit"`
	PreferredAudioLang    *string   `json:"preferred_audio_language"`
	PreferredSubtitleLang *string   `json:"preferred_subtitle_language"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type Media struct {
	ID              uuid.UUID  `json:"id"`
	LibraryID       *uuid.UUID `json:"library_id"`
	Title           string     `json:"title"`
	Overview        *string    `json:"overview"`
	ReleaseDate     *time.Time `json:"release_date"`
	PosterURL       *string    `json:"poster_url"`
	BackdropURL     *string    `json:"backdrop_url"`
	MediaType       string     `json:"media_type"`
	IMDBID          *string    `json:"imdb_id"`
	TMDBID          *int       `json:"tmdb_id"`
	RatingAverage   *float64   `json:"rating_average"`
	RatingCount     int        `json:"rating_count"`
	DurationMinutes *int       `json:"duration_minutes"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	// Relations
	Genres []Genre     `json:"genres,omitempty"`
	Tags   []Tag       `json:"tags,omitempty"`
	Files  []MediaFile `json:"files,omitempty"`
}

type Library struct {
	ID               uuid.UUID                `json:"id"`
	Name             string                   `json:"name"`
	LibraryType      string                   `json:"library_type"`
	Language         string                   `json:"language"`
	Scanner          string                   `json:"scanner"`
	Agent            string                   `json:"agent"`
	Visibility       map[string]any           `json:"visibility"`
	AdvancedSettings map[string]any           `json:"advanced_settings"`
	MetadataSettings *MetadataLibrarySettings `json:"metadata_settings,omitempty"`
	Paths            []LibraryPath            `json:"paths"`
	CreatedBy        *uuid.UUID               `json:"created_by"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
}

type LibraryPath struct {
	ID        uuid.UUID `json:"id"`
	LibraryID uuid.UUID `json:"library_id"`
	Path      string    `json:"path"`
	Priority  int       `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
}

type LibraryJob struct {
	ID          uuid.UUID      `json:"id"`
	LibraryID   uuid.UUID      `json:"library_id"`
	JobType     string         `json:"job_type"`
	Status      string         `json:"status"`
	Payload     map[string]any `json:"payload"`
	Logs        *string        `json:"logs"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	StartedAt   *time.Time     `json:"started_at"`
	CompletedAt *time.Time     `json:"completed_at"`
}

type MediaFile struct {
	ID              uuid.UUID `json:"id"`
	MediaID         uuid.UUID `json:"media_id"`
	FilePath        string    `json:"file_path"`
	FileSize        *int64    `json:"file_size"`
	MimeType        *string   `json:"mime_type"`
	Quality         *string   `json:"quality"`
	DurationSeconds *int      `json:"duration_seconds"`
	CreatedAt       time.Time `json:"created_at"`
}

type TVSeries struct {
	ID            uuid.UUID  `json:"id"`
	MediaID       uuid.UUID  `json:"media_id"`
	TotalSeasons  int        `json:"total_seasons"`
	TotalEpisodes int        `json:"total_episodes"`
	Status        *string    `json:"status"`
	FirstAirDate  *time.Time `json:"first_air_date"`
	LastAirDate   *time.Time `json:"last_air_date"`
	RootPath      *string    `json:"root_path"`
}

type TVSeason struct {
	ID           uuid.UUID  `json:"id"`
	SeriesID     uuid.UUID  `json:"series_id"`
	SeasonNumber int        `json:"season_number"`
	Title        *string    `json:"title"`
	Overview     *string    `json:"overview"`
	PosterURL    *string    `json:"poster_url"`
	AirDate      *time.Time `json:"air_date"`
	EpisodeCount int        `json:"episode_count"`
	CreatedAt    time.Time  `json:"created_at"`
	FolderPath   *string    `json:"folder_path"`

	Episodes []TVEpisode `json:"episodes,omitempty"`
}

type TVEpisode struct {
	ID              uuid.UUID            `json:"id"`
	SeasonID        uuid.UUID            `json:"season_id"`
	EpisodeNumber   int                  `json:"episode_number"`
	Title           *string              `json:"title"`
	Overview        *string              `json:"overview"`
	StillURL        *string              `json:"still_url"`
	AirDate         *time.Time           `json:"air_date"`
	DurationMinutes *int                 `json:"duration_minutes"`
	FilePath        *string              `json:"file_path"`
	MediaFileID     *uuid.UUID           `json:"media_file_id"`
	AudioTracks     []MediaAudioTrack    `json:"audio_tracks,omitempty"`
	SubtitleTracks  []MediaSubtitleTrack `json:"subtitle_tracks,omitempty"`
	CreatedAt       time.Time            `json:"created_at"`
}

type MediaAudioTrack struct {
	ID          uuid.UUID `json:"id"`
	MediaFileID uuid.UUID `json:"media_file_id"`
	Language    *string   `json:"language"`
	Codec       *string   `json:"codec"`
	Channels    *string   `json:"channels"`
	Bitrate     *int      `json:"bitrate"`
	Default     bool      `json:"default_track"`
	Forced      bool      `json:"forced_track"`
	TrackIndex  *int      `json:"track_index"`
	CreatedAt   time.Time `json:"created_at"`
}

type MediaSubtitleTrack struct {
	ID          uuid.UUID `json:"id"`
	MediaFileID uuid.UUID `json:"media_file_id"`
	Language    *string   `json:"language"`
	Codec       *string   `json:"codec"`
	Default     bool      `json:"default_track"`
	Forced      bool      `json:"forced_track"`
	TrackIndex  *int      `json:"track_index"`
	CreatedAt   time.Time `json:"created_at"`
}

type WatchHistory struct {
	ID             uuid.UUID  `json:"id"`
	ProfileID      uuid.UUID  `json:"profile_id"`
	MediaID        *uuid.UUID `json:"media_id"`
	EpisodeID      *uuid.UUID `json:"episode_id"`
	WatchedSeconds int        `json:"watched_seconds"`
	TotalSeconds   *int       `json:"total_seconds"`
	Completed      bool       `json:"completed"`
	LastWatchedAt  time.Time  `json:"last_watched_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type Watchlist struct {
	ID        uuid.UUID `json:"id"`
	ProfileID uuid.UUID `json:"profile_id"`
	MediaID   uuid.UUID `json:"media_id"`
	CreatedAt time.Time `json:"created_at"`

	Media *Media `json:"media,omitempty"`
}

type Tag struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Color     *string   `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

type Genre struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Rating struct {
	ID        uuid.UUID `json:"id"`
	MediaID   uuid.UUID `json:"media_id"`
	ProfileID uuid.UUID `json:"profile_id"`
	Rating    int       `json:"rating"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ParentalControl struct {
	ID            uuid.UUID   `json:"id"`
	ProfileID     uuid.UUID   `json:"profile_id"`
	MaxRating     *string     `json:"max_rating"`
	BlockedGenres []uuid.UUID `json:"blocked_genres"`
	BlockedMedia  []uuid.UUID `json:"blocked_media"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

type MetadataSettings struct {
	ProviderPriority []string             `json:"provider_priority"`
	StoreMode        string               `json:"store_mode"`
	CachePath        string               `json:"cache_path"`
	PreferLocal      bool                 `json:"prefer_local"`
	WriteNFO         bool                 `json:"write_nfo"`
	WriteImages      bool                 `json:"write_images"`
	SaveToLibrary    bool                 `json:"save_to_library"`
	RatingProvider   string               `json:"rating_provider"`
	Providers        MetadataProviderKeys `json:"providers"`
}

type MetadataProviderKeys struct {
	TMDBAPIKey string `json:"tmdb_api_key"`
	TVDBAPIKey string `json:"tvdb_api_key"`
	TVDBPin    string `json:"tvdb_pin,omitempty"`
	IMDbAPIKey string `json:"imdb_api_key"`
}

type MetadataLibrarySettings struct {
	ProviderPriority []string `json:"provider_priority,omitempty"`
	StoreMode        string   `json:"store_mode,omitempty"`
	CachePath        string   `json:"cache_path,omitempty"`
	PreferLocal      *bool    `json:"prefer_local,omitempty"`
	WriteNFO         *bool    `json:"write_nfo,omitempty"`
	WriteImages      *bool    `json:"write_images,omitempty"`
	SaveToLibrary    *bool    `json:"save_to_library,omitempty"`
}
