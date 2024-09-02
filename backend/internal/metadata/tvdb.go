package metadata

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type TVDBProvider struct {
	APIKey  string
	Pin     string
	Token   string
	client  *http.Client
	baseURL string
}

func NewTVDBProvider(apiKey, pin string) *TVDBProvider {
	return &TVDBProvider{
		APIKey:  apiKey,
		Pin:     pin,
		client:  &http.Client{Timeout: 30 * time.Second},
		baseURL: "https://api4.thetvdb.com/v4",
	}
}

type tvdbLoginResponse struct {
	Data struct {
		Token string `json:"token"`
	} `json:"data"`
}

type tvdbSearchResponse struct {
	Data []tvdbSearchResult `json:"data"`
}

type tvdbSearchResult struct {
	ID         string  `json:"tvdb_id"`
	Title      string  `json:"name"`
	Overview   string  `json:"overview"`
	FirstAired *string `json:"first_air_time"`
	Poster     *string `json:"image"`
	Banner     *string `json:"banner"`
}

type tvdbSeriesDetails struct {
	Data struct {
		ID         string  `json:"tvdb_id"`
		Name       string  `json:"name"`
		Overview   string  `json:"overview"`
		FirstAired *string `json:"first_air_time"`
		Poster     *string `json:"image"`
		Banner     *string `json:"banner"`
		Genres     []struct {
			Name string `json:"name"`
		} `json:"genres"`
		Rating  *float64 `json:"rating"`
		Runtime *int     `json:"runtime"`
		IMDBID  *string  `json:"imdb_id"`
	} `json:"data"`
}

func (p *TVDBProvider) ensureToken() error {
	if p.Token != "" {
		return nil
	}
	if p.APIKey == "" {
		return fmt.Errorf("TVDB API key not configured")
	}
	loginURL := fmt.Sprintf("%s/login", p.baseURL)
	body := map[string]string{
		"apikey": p.APIKey,
	}
	// PIN is optional for TVDB v4 API (some accounts may not require it)
	if p.Pin != "" {
		body["pin"] = p.Pin
	}
	jsonBody, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", loginURL, strings.NewReader(string(jsonBody)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("TVDB login failed: HTTP %d", resp.StatusCode)
	}
	var loginResp tvdbLoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return err
	}
	p.Token = loginResp.Data.Token
	return nil
}

func (p *TVDBProvider) authenticatedGet(url string) ([]byte, error) {
	if err := p.ensureToken(); err != nil {
		return nil, err
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+p.Token)
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		p.Token = ""
		return nil, fmt.Errorf("TVDB token expired")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TVDB API error: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func (p *TVDBProvider) SearchMovie(query string, year *int) ([]SearchResult, error) {
	return nil, fmt.Errorf("TVDB does not support movies")
}

func (p *TVDBProvider) SearchTV(query string, year *int) ([]SearchResult, error) {
	if err := p.ensureToken(); err != nil {
		return nil, err
	}
	u := fmt.Sprintf("%s/search?query=%s&type=series", p.baseURL, url.QueryEscape(query))
	data, err := p.authenticatedGet(u)
	if err != nil {
		return nil, err
	}
	var resp tvdbSearchResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	results := make([]SearchResult, 0, len(resp.Data))
	for _, r := range resp.Data {
		var releaseDate *time.Time
		if r.FirstAired != nil && *r.FirstAired != "" {
			if t, err := time.Parse("2006-01-02", *r.FirstAired); err == nil {
				releaseDate = &t
			}
		}
		posterURL := r.Poster
		if posterURL != nil && !strings.HasPrefix(*posterURL, "http") {
			url := "https://artworks.thetvdb.com" + *posterURL
			posterURL = &url
		}
		results = append(results, SearchResult{
			ID:          r.ID,
			Title:       r.Title,
			ReleaseDate: releaseDate,
			Overview:    r.Overview,
			PosterURL:   posterURL,
		})
	}
	return results, nil
}

func (p *TVDBProvider) GetMovieDetails(id string) (*MovieDetails, error) {
	return nil, fmt.Errorf("TVDB does not support movies")
}

func (p *TVDBProvider) GetTVDetails(id string) (*TVDetails, error) {
	if err := p.ensureToken(); err != nil {
		return nil, err
	}
	u := fmt.Sprintf("%s/series/%s/extended", p.baseURL, id)
	data, err := p.authenticatedGet(u)
	if err != nil {
		return nil, err
	}
	var resp tvdbSeriesDetails
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	genres := make([]string, len(resp.Data.Genres))
	for i, g := range resp.Data.Genres {
		genres[i] = g.Name
	}
	var firstAirDate *time.Time
	if resp.Data.FirstAired != nil && *resp.Data.FirstAired != "" {
		if t, err := time.Parse("2006-01-02", *resp.Data.FirstAired); err == nil {
			firstAirDate = &t
		}
	}
	posterURL := resp.Data.Poster
	if posterURL != nil && !strings.HasPrefix(*posterURL, "http") {
		url := "https://artworks.thetvdb.com" + *posterURL
		posterURL = &url
	}
	backdropURL := resp.Data.Banner
	if backdropURL != nil && !strings.HasPrefix(*backdropURL, "http") {
		url := "https://artworks.thetvdb.com" + *backdropURL
		backdropURL = &url
	}
	return &TVDetails{
		ID:           resp.Data.ID,
		Name:         resp.Data.Name,
		Overview:     resp.Data.Overview,
		FirstAirDate: firstAirDate,
		PosterURL:    posterURL,
		BackdropURL:  backdropURL,
		Genres:       genres,
		Rating:       resp.Data.Rating,
		IMDBID:       resp.Data.IMDBID,
	}, nil
}

func (p *TVDBProvider) GetTVSeasonDetails(seriesID string, seasonNumber int) (*SeasonDetails, error) {
	return nil, fmt.Errorf("TVDB season details not yet implemented")
}

func (p *TVDBProvider) GetTVEpisodeDetails(seriesID string, seasonNumber, episodeNumber int) (*EpisodeDetails, error) {
	return nil, fmt.Errorf("TVDB episode details not yet implemented")
}

func (p *TVDBProvider) GetRating(imdbID string) (*Rating, error) {
	return nil, fmt.Errorf("TVDB does not provide IMDb ratings")
}
