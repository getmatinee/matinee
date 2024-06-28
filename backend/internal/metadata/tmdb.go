package metadata

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type TMDBProvider struct {
	APIKey string
	client *http.Client
	baseURL string
}

func NewTMDBProvider(apiKey string) *TMDBProvider {
	return &TMDBProvider{
		APIKey:  apiKey,
		client:  &http.Client{Timeout: 30 * time.Second},
		baseURL: "https://api.themoviedb.org/3",
	}
}

type tmdbSearchResponse struct {
	Results []tmdbSearchResult `json:"results"`
}

type tmdbSearchResult struct {
	ID            int     `json:"id"`
	Title         *string `json:"title"`
	Name          *string `json:"name"`
	ReleaseDate   *string `json:"release_date"`
	FirstAirDate  *string `json:"first_air_date"`
	Overview      string  `json:"overview"`
	PosterPath    *string `json:"poster_path"`
	BackdropPath  *string `json:"backdrop_path"`
}

type tmdbMovieDetails struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Overview    string   `json:"overview"`
	ReleaseDate *string  `json:"release_date"`
	PosterPath  *string  `json:"poster_path"`
	BackdropPath *string `json:"backdrop_path"`
	Genres      []struct {
		Name string `json:"name"`
	} `json:"genres"`
	VoteAverage float64 `json:"vote_average"`
	Runtime     *int    `json:"runtime"`
	IMDBID      *string `json:"imdb_id"`
}

type tmdbTVDetails struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Overview    string   `json:"overview"`
	FirstAirDate *string `json:"first_air_date"`
	PosterPath  *string  `json:"poster_path"`
	BackdropPath *string `json:"backdrop_path"`
	Genres      []struct {
		Name string `json:"name"`
	} `json:"genres"`
	VoteAverage float64 `json:"vote_average"`
	Seasons     []struct {
		SeasonNumber int     `json:"season_number"`
		Name         string  `json:"name"`
		AirDate      *string `json:"air_date"`
		EpisodeCount int     `json:"episode_count"`
		PosterPath   *string `json:"poster_path"`
	} `json:"seasons"`
	ExternalIDs struct {
		IMDBID *string `json:"imdb_id"`
	} `json:"external_ids"`
}

type tmdbSeasonDetails struct {
	ID           string `json:"_id"`
	Name         string `json:"name"`
	Overview     string `json:"overview"`
	SeasonNumber int    `json:"season_number"`
	AirDate      *string `json:"air_date"`
	PosterPath   *string `json:"poster_path"`
	Episodes     []struct {
		EpisodeNumber int     `json:"episode_number"`
		Name          string  `json:"name"`
		Overview      string  `json:"overview"`
		AirDate       *string `json:"air_date"`
		StillPath     *string `json:"still_path"`
		VoteAverage   float64 `json:"vote_average"`
		Runtime       *int    `json:"runtime"`
	} `json:"episodes"`
}

type tmdbEpisodeDetails struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Overview     string  `json:"overview"`
	SeasonNumber int     `json:"season_number"`
	EpisodeNumber int    `json:"episode_number"`
	AirDate      *string `json:"air_date"`
	StillPath    *string `json:"still_path"`
	VoteAverage  float64 `json:"vote_average"`
	Runtime      *int    `json:"runtime"`
}

func (p *TMDBProvider) imageURL(path *string, size string) *string {
	if path == nil || *path == "" {
		return nil
	}
	if strings.HasPrefix(*path, "http") {
		return path
	}
	url := fmt.Sprintf("https://image.tmdb.org/t/p/%s%s", size, *path)
	return &url
}

func (p *TMDBProvider) SearchMovie(query string, year *int) ([]SearchResult, error) {
	if p.APIKey == "" {
		return nil, fmt.Errorf("TMDB API key not configured")
	}
	u := fmt.Sprintf("%s/search/movie?api_key=%s&query=%s", p.baseURL, p.APIKey, url.QueryEscape(query))
	if year != nil {
		u += fmt.Sprintf("&year=%d", *year)
	}
	data, err := httpGet(p.client, u, nil)
	if err != nil {
		return nil, err
	}
	var resp tmdbSearchResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	results := make([]SearchResult, 0, len(resp.Results))
	for _, r := range resp.Results {
		var releaseDate *time.Time
		if r.ReleaseDate != nil && *r.ReleaseDate != "" {
			if t, err := time.Parse("2006-01-02", *r.ReleaseDate); err == nil {
				releaseDate = &t
			}
		}
		title := ""
		if r.Title != nil {
			title = *r.Title
		}
		results = append(results, SearchResult{
			ID:          strconv.Itoa(r.ID),
			Title:       title,
			ReleaseDate: releaseDate,
			Overview:    r.Overview,
			PosterURL:   p.imageURL(r.PosterPath, "w500"),
			BackdropURL: p.imageURL(r.BackdropPath, "w1280"),
		})
	}
	return results, nil
}

func (p *TMDBProvider) SearchTV(query string, year *int) ([]SearchResult, error) {
	if p.APIKey == "" {
		return nil, fmt.Errorf("TMDB API key not configured")
	}
	u := fmt.Sprintf("%s/search/tv?api_key=%s&query=%s", p.baseURL, p.APIKey, url.QueryEscape(query))
	if year != nil {
		u += fmt.Sprintf("&first_air_date_year=%d", *year)
	}
	data, err := httpGet(p.client, u, nil)
	if err != nil {
		return nil, err
	}
	var resp tmdbSearchResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	results := make([]SearchResult, 0, len(resp.Results))
	for _, r := range resp.Results {
		var releaseDate *time.Time
		if r.FirstAirDate != nil && *r.FirstAirDate != "" {
			if t, err := time.Parse("2006-01-02", *r.FirstAirDate); err == nil {
				releaseDate = &t
			}
		}
		title := ""
		if r.Name != nil {
			title = *r.Name
		}
		results = append(results, SearchResult{
			ID:          strconv.Itoa(r.ID),
			Title:       title,
			ReleaseDate: releaseDate,
			Overview:    r.Overview,
			PosterURL:   p.imageURL(r.PosterPath, "w500"),
			BackdropURL: p.imageURL(r.BackdropPath, "w1280"),
		})
	}
	return results, nil
}

func (p *TMDBProvider) GetMovieDetails(id string) (*MovieDetails, error) {
	if p.APIKey == "" {
		return nil, fmt.Errorf("TMDB API key not configured")
	}
	u := fmt.Sprintf("%s/movie/%s?api_key=%s&append_to_response=external_ids", p.baseURL, id, p.APIKey)
	data, err := httpGet(p.client, u, nil)
	if err != nil {
		return nil, err
	}
	var resp tmdbMovieDetails
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	genres := make([]string, len(resp.Genres))
	for i, g := range resp.Genres {
		genres[i] = g.Name
	}
	var releaseDate *time.Time
	if resp.ReleaseDate != nil && *resp.ReleaseDate != "" {
		if t, err := time.Parse("2006-01-02", *resp.ReleaseDate); err == nil {
			releaseDate = &t
		}
	}
	var rating *float64
	if resp.VoteAverage > 0 {
		rating = &resp.VoteAverage
	}
	return &MovieDetails{
		ID:          strconv.Itoa(resp.ID),
		Title:       resp.Title,
		Overview:    resp.Overview,
		ReleaseDate: releaseDate,
		PosterURL:   p.imageURL(resp.PosterPath, "w500"),
		BackdropURL: p.imageURL(resp.BackdropPath, "w1280"),
		Genres:      genres,
		Rating:      rating,
		Runtime:     resp.Runtime,
		IMDBID:      resp.IMDBID,
	}, nil
}

func (p *TMDBProvider) GetTVDetails(id string) (*TVDetails, error) {
	if p.APIKey == "" {
		return nil, fmt.Errorf("TMDB API key not configured")
	}
	u := fmt.Sprintf("%s/tv/%s?api_key=%s&append_to_response=external_ids", p.baseURL, id, p.APIKey)
	data, err := httpGet(p.client, u, nil)
	if err != nil {
		return nil, err
	}
	var resp tmdbTVDetails
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	genres := make([]string, len(resp.Genres))
	for i, g := range resp.Genres {
		genres[i] = g.Name
	}
	var firstAirDate *time.Time
	if resp.FirstAirDate != nil && *resp.FirstAirDate != "" {
		if t, err := time.Parse("2006-01-02", *resp.FirstAirDate); err == nil {
			firstAirDate = &t
		}
	}
	var rating *float64
	if resp.VoteAverage > 0 {
		rating = &resp.VoteAverage
	}
	seasons := make([]SeasonInfo, len(resp.Seasons))
	for i, s := range resp.Seasons {
		var airDate *time.Time
		if s.AirDate != nil && *s.AirDate != "" {
			if t, err := time.Parse("2006-01-02", *s.AirDate); err == nil {
				airDate = &t
			}
		}
		seasons[i] = SeasonInfo{
			SeasonNumber: s.SeasonNumber,
			Name:         s.Name,
			AirDate:      airDate,
			EpisodeCount: s.EpisodeCount,
			PosterURL:    p.imageURL(s.PosterPath, "w500"),
		}
	}
	return &TVDetails{
		ID:          strconv.Itoa(resp.ID),
		Name:        resp.Name,
		Overview:    resp.Overview,
		FirstAirDate: firstAirDate,
		PosterURL:   p.imageURL(resp.PosterPath, "w500"),
		BackdropURL: p.imageURL(resp.BackdropPath, "w1280"),
		Genres:      genres,
		Rating:      rating,
		Seasons:     seasons,
		IMDBID:      resp.ExternalIDs.IMDBID,
	}, nil
}

func (p *TMDBProvider) GetTVSeasonDetails(seriesID string, seasonNumber int) (*SeasonDetails, error) {
	if p.APIKey == "" {
		return nil, fmt.Errorf("TMDB API key not configured")
	}
	u := fmt.Sprintf("%s/tv/%s/season/%d?api_key=%s", p.baseURL, seriesID, seasonNumber, p.APIKey)
	data, err := httpGet(p.client, u, nil)
	if err != nil {
		return nil, err
	}
	var resp tmdbSeasonDetails
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	var airDate *time.Time
	if resp.AirDate != nil && *resp.AirDate != "" {
		if t, err := time.Parse("2006-01-02", *resp.AirDate); err == nil {
			airDate = &t
		}
	}
	episodes := make([]EpisodeInfo, len(resp.Episodes))
	for i, e := range resp.Episodes {
		var epAirDate *time.Time
		if e.AirDate != nil && *e.AirDate != "" {
			if t, err := time.Parse("2006-01-02", *e.AirDate); err == nil {
				epAirDate = &t
			}
		}
		var rating *float64
		if e.VoteAverage > 0 {
			rating = &e.VoteAverage
		}
		episodes[i] = EpisodeInfo{
			EpisodeNumber: e.EpisodeNumber,
			Name:          e.Name,
			Overview:      e.Overview,
			AirDate:       epAirDate,
			StillURL:      p.imageURL(e.StillPath, "w500"),
			Rating:        rating,
			Runtime:       e.Runtime,
		}
	}
	return &SeasonDetails{
		ID:           resp.ID,
		Name:         resp.Name,
		Overview:     resp.Overview,
		SeasonNumber: resp.SeasonNumber,
		AirDate:      airDate,
		PosterURL:    p.imageURL(resp.PosterPath, "w500"),
		Episodes:     episodes,
	}, nil
}

func (p *TMDBProvider) GetTVEpisodeDetails(seriesID string, seasonNumber, episodeNumber int) (*EpisodeDetails, error) {
	if p.APIKey == "" {
		return nil, fmt.Errorf("TMDB API key not configured")
	}
	u := fmt.Sprintf("%s/tv/%s/season/%d/episode/%d?api_key=%s", p.baseURL, seriesID, seasonNumber, episodeNumber, p.APIKey)
	data, err := httpGet(p.client, u, nil)
	if err != nil {
		return nil, err
	}
	var resp tmdbEpisodeDetails
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	var airDate *time.Time
	if resp.AirDate != nil && *resp.AirDate != "" {
		if t, err := time.Parse("2006-01-02", *resp.AirDate); err == nil {
			airDate = &t
		}
	}
	var rating *float64
	if resp.VoteAverage > 0 {
		rating = &resp.VoteAverage
	}
	return &EpisodeDetails{
		ID:            resp.ID,
		Name:          resp.Name,
		Overview:      resp.Overview,
		SeasonNumber:  resp.SeasonNumber,
		EpisodeNumber: resp.EpisodeNumber,
		AirDate:       airDate,
		StillURL:      p.imageURL(resp.StillPath, "w500"),
		Rating:        rating,
		Runtime:       resp.Runtime,
	}, nil
}

func (p *TMDBProvider) GetRating(imdbID string) (*Rating, error) {
	return nil, fmt.Errorf("TMDB does not provide IMDb ratings")
}

