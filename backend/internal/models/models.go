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

