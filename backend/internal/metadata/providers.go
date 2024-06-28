package metadata

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type Provider interface {
	SearchMovie(query string, year *int) ([]SearchResult, error)
	SearchTV(query string, year *int) ([]SearchResult, error)
	GetMovieDetails(id string) (*MovieDetails, error)
	GetTVDetails(id string) (*TVDetails, error)
	GetTVSeasonDetails(seriesID string, seasonNumber int) (*SeasonDetails, error)
	GetTVEpisodeDetails(seriesID string, seasonNumber, episodeNumber int) (*EpisodeDetails, error)
	GetRating(imdbID string) (*Rating, error)
}

type SearchResult struct {
	ID          string
	Title       string
	ReleaseDate *time.Time
	Overview    string
	PosterURL   *string
	BackdropURL *string
}

type MovieDetails struct {
	ID          string
	Title       string
	Overview    string
	ReleaseDate *time.Time
	PosterURL   *string
	BackdropURL *string
	Genres      []string
	Rating      *float64
	Runtime     *int
	IMDBID      *string
}

type TVDetails struct {
	ID          string
	Name        string
	Overview    string
	FirstAirDate *time.Time
	PosterURL   *string
	BackdropURL *string
	Genres      []string
	Rating      *float64
	Seasons     []SeasonInfo
	IMDBID      *string
}

type SeasonInfo struct {
	SeasonNumber int
	Name         string
	AirDate      *time.Time
	EpisodeCount int
	PosterURL    *string
}

type SeasonDetails struct {
	ID           string
	Name         string
	Overview     string
	SeasonNumber int
	AirDate      *time.Time
	PosterURL    *string
	Episodes     []EpisodeInfo
}

type EpisodeInfo struct {
	EpisodeNumber int
	Name          string
	Overview      string
	AirDate       *time.Time
	StillURL      *string
	Rating        *float64
	Runtime       *int
}

type EpisodeDetails struct {
	ID           string
	Name         string
	Overview     string
	SeasonNumber int
	EpisodeNumber int
	AirDate      *time.Time
	StillURL     *string
	Rating       *float64
	Runtime      *int
}

type Rating struct {
	Source string
	Value  float64
	Votes  int
}

func httpGet(client *http.Client, url string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}

