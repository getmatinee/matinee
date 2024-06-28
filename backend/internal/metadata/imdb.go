package metadata

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type IMDbProvider struct {
	client *http.Client
}

func NewIMDbProvider() *IMDbProvider {
	return &IMDbProvider{
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

var imdbRatingRegex = regexp.MustCompile(`(?i)ratingValue["\s]*:["\s]*([0-9.]+)`)
var imdbVotesRegex = regexp.MustCompile(`(?i)ratingCount["\s]*:["\s]*([0-9]+)`)

func (p *IMDbProvider) SearchMovie(query string, year *int) ([]SearchResult, error) {
	return nil, fmt.Errorf("IMDb provider only supports ratings")
}

func (p *IMDbProvider) SearchTV(query string, year *int) ([]SearchResult, error) {
	return nil, fmt.Errorf("IMDb provider only supports ratings")
}

func (p *IMDbProvider) GetMovieDetails(id string) (*MovieDetails, error) {
	return nil, fmt.Errorf("IMDb provider only supports ratings")
}

func (p *IMDbProvider) GetTVDetails(id string) (*TVDetails, error) {
	return nil, fmt.Errorf("IMDb provider only supports ratings")
}

func (p *IMDbProvider) GetTVSeasonDetails(seriesID string, seasonNumber int) (*SeasonDetails, error) {
	return nil, fmt.Errorf("IMDb provider only supports ratings")
}

func (p *IMDbProvider) GetTVEpisodeDetails(seriesID string, seasonNumber, episodeNumber int) (*EpisodeDetails, error) {
	return nil, fmt.Errorf("IMDb provider only supports ratings")
}

func (p *IMDbProvider) GetRating(imdbID string) (*Rating, error) {
	if !strings.HasPrefix(imdbID, "tt") {
		imdbID = "tt" + strings.TrimLeft(imdbID, "0")
	}
	url := fmt.Sprintf("https://www.imdb.com/title/%s", imdbID)
	data, err := httpGet(p.client, url, map[string]string{
		"User-Agent": "Mozilla/5.0 (compatible; goFlix/1.0)",
	})
	if err != nil {
		return nil, err
	}
	content := string(data)
	ratingMatch := imdbRatingRegex.FindStringSubmatch(content)
	votesMatch := imdbVotesRegex.FindStringSubmatch(content)
	if len(ratingMatch) < 2 {
		return nil, fmt.Errorf("could not parse IMDb rating")
	}
	rating, err := strconv.ParseFloat(ratingMatch[1], 64)
	if err != nil {
		return nil, err
	}
	votes := 0
	if len(votesMatch) >= 2 {
		if v, err := strconv.Atoi(votesMatch[1]); err == nil {
			votes = v
		}
	}
	return &Rating{
		Source: "imdb",
		Value:  rating,
		Votes:  votes,
	}, nil
}

