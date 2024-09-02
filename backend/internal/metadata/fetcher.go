package metadata

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/goflix/backend/internal/models"
)

type MetadataFetcher struct {
	tmdb     *TMDBProvider
	tvdb     *TVDBProvider
	imdb     *IMDbProvider
	settings models.MetadataSettings
}

func NewMetadataFetcher(settings models.MetadataSettings) *MetadataFetcher {
	f := &MetadataFetcher{
		settings: settings,
	}
	if settings.Providers.TMDBAPIKey != "" {
		f.tmdb = NewTMDBProvider(settings.Providers.TMDBAPIKey)
	}
	if settings.Providers.TVDBAPIKey != "" {
		f.tvdb = NewTVDBProvider(settings.Providers.TVDBAPIKey, settings.Providers.TVDBPin)
	}
	if settings.RatingProvider == "imdb" {
		f.imdb = NewIMDbProvider()
	}
	return f
}

func (f *MetadataFetcher) FetchMovieMetadata(title string, year *int) (*MovieDetails, error) {
	for _, provider := range f.settings.ProviderPriority {
		switch provider {
		case "tmdb":
			if f.tmdb == nil {
				continue
			}
			results, err := f.tmdb.SearchMovie(title, year)
			if err != nil || len(results) == 0 {
				continue
			}
			details, err := f.tmdb.GetMovieDetails(results[0].ID)
			if err != nil {
				continue
			}
			if f.settings.RatingProvider == "imdb" && details.IMDBID != nil && f.imdb != nil {
				if rating, err := f.imdb.GetRating(*details.IMDBID); err == nil {
					details.Rating = &rating.Value
				}
			}
			return details, nil
		case "tvdb":
			continue
		}
	}
	return nil, fmt.Errorf("no metadata found for movie: %s", title)
}

func (f *MetadataFetcher) FetchTVMetadata(title string, year *int) (*TVDetails, error) {
	for _, provider := range f.settings.ProviderPriority {
		switch provider {
		case "tmdb":
			if f.tmdb == nil {
				continue
			}
			results, err := f.tmdb.SearchTV(title, year)
			if err != nil || len(results) == 0 {
				continue
			}
			details, err := f.tmdb.GetTVDetails(results[0].ID)
			if err != nil {
				continue
			}
			if f.settings.RatingProvider == "imdb" && details.IMDBID != nil && f.imdb != nil {
				if rating, err := f.imdb.GetRating(*details.IMDBID); err == nil {
					details.Rating = &rating.Value
				}
			}
			return details, nil
		case "tvdb":
			if f.tvdb == nil {
				continue
			}
			results, err := f.tvdb.SearchTV(title, year)
			if err != nil || len(results) == 0 {
				continue
			}
			details, err := f.tvdb.GetTVDetails(results[0].ID)
			if err != nil {
				continue
			}
			if f.settings.RatingProvider == "imdb" && details.IMDBID != nil && f.imdb != nil {
				if rating, err := f.imdb.GetRating(*details.IMDBID); err == nil {
					details.Rating = &rating.Value
				}
			}
			return details, nil
		}
	}
	return nil, fmt.Errorf("no metadata found for TV series: %s", title)
}

func (f *MetadataFetcher) FetchEpisodeMetadata(seriesID string, seasonNumber, episodeNumber int) (*EpisodeDetails, error) {
	for _, provider := range f.settings.ProviderPriority {
		switch provider {
		case "tmdb":
			if f.tmdb == nil {
				continue
			}
			details, err := f.tmdb.GetTVEpisodeDetails(seriesID, seasonNumber, episodeNumber)
			if err == nil {
				return details, nil
			}
		case "tvdb":
			continue
		}
	}
	return nil, fmt.Errorf("no metadata found for episode")
}

func (f *MetadataFetcher) DownloadImage(url string, destPath string) error {
	if url == "" {
		return fmt.Errorf("empty URL")
	}
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}
	file, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.Copy(file, resp.Body)
	return err
}

func (f *MetadataFetcher) GetImagePath(mediaPath string, imageType string, storeMode string, cachePath string) string {
	if storeMode == "cache" && cachePath != "" {
		base := filepath.Base(mediaPath)
		name := strings.TrimSuffix(base, filepath.Ext(base))
		return filepath.Join(cachePath, "images", imageType, name+".jpg")
	}
	base := filepath.Dir(mediaPath)
	name := strings.TrimSuffix(filepath.Base(mediaPath), filepath.Ext(mediaPath))
	return filepath.Join(base, name+"."+imageType+".jpg")
}
