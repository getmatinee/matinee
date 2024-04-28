package hls

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// Service provides HLS packaging and management
type Service struct {
	db          *sql.DB
	Transcoder  *Transcoder // Public for access from api package
	playlistSvc *PlaylistService
	hlsRootPath string
}

// NewService creates a new HLS service
func NewService(db *sql.DB, ffmpegPath, ffprobePath, hlsRootPath string) *Service {
	return &Service{
		db:          db,
		Transcoder:  NewTranscoder(ffmpegPath, ffprobePath, hlsRootPath),
		playlistSvc: NewPlaylistService(),
		hlsRootPath: hlsRootPath,
	}
}

// HLSAsset represents an HLS-packaged media file
type HLSAsset struct {
	ID            uuid.UUID
	MediaFileID   uuid.UUID
	InputPath     string
	HLSRootPath   string
	Status        string // pending, processing, ready, failed
	Duration      *int
	VideoCodec    *string
	AudioCodecs   []string
	SubtitleLangs []string
	ErrorMessage  *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// CreateOrGetAsset creates a new HLS asset or returns existing one
func (s *Service) CreateOrGetAsset(ctx context.Context, mediaFileID uuid.UUID, inputPath string) (*HLSAsset, error) {
	// Check if asset already exists
	var asset HLSAsset
	var audioCodecsJSON, subtitleLangsJSON []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT id, media_file_id, input_path, hls_root_path, status, duration_seconds,
		       video_codec, audio_codecs, subtitle_languages, error_message, created_at, updated_at
		FROM hls_assets WHERE media_file_id = $1
	`, mediaFileID).Scan(
		&asset.ID, &asset.MediaFileID, &asset.InputPath, &asset.HLSRootPath,
		&asset.Status, &asset.Duration, &asset.VideoCodec,
		&audioCodecsJSON, &subtitleLangsJSON, &asset.ErrorMessage,
		&asset.CreatedAt, &asset.UpdatedAt,
	)

	if err == nil {
		// Unmarshal JSONB arrays
		if len(audioCodecsJSON) > 0 {
			json.Unmarshal(audioCodecsJSON, &asset.AudioCodecs)
		}
		if len(subtitleLangsJSON) > 0 {
			json.Unmarshal(subtitleLangsJSON, &asset.SubtitleLangs)
		}
		// Asset exists, return it
		return &asset, nil
	} else if err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to query asset: %w", err)
	}

	// Create new asset
	assetID := uuid.New()
	hlsRootPath := filepath.Join(s.hlsRootPath, assetID.String())

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO hls_assets (id, media_file_id, input_path, hls_root_path, status)
		VALUES ($1, $2, $3, $4, 'pending')
	`, assetID, mediaFileID, inputPath, hlsRootPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create asset: %w", err)
	}

	return &HLSAsset{
		ID:          assetID,
		MediaFileID: mediaFileID,
		InputPath:   inputPath,
		HLSRootPath: hlsRootPath,
		Status:      "pending",
	}, nil
}

// ProcessAsset processes a media file into HLS format
func (s *Service) ProcessAsset(ctx context.Context, assetID uuid.UUID) error {
	// Get asset
	var asset HLSAsset
	err := s.db.QueryRowContext(ctx, `
		SELECT id, media_file_id, input_path, hls_root_path, status
		FROM hls_assets WHERE id = $1
	`, assetID).Scan(
		&asset.ID, &asset.MediaFileID, &asset.InputPath, &asset.HLSRootPath, &asset.Status,
	)
	if err != nil {
		return fmt.Errorf("failed to get asset: %w", err)
	}

	// Update status to processing
	_, err = s.db.ExecContext(ctx, `
		UPDATE hls_assets SET status = 'processing', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, assetID)
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	// Probe media file
	probeInfo, err := ProbeMedia(s.Transcoder.FFProbePath, asset.InputPath)
	if err != nil {
		s.updateAssetError(ctx, assetID, fmt.Sprintf("probe failed: %v", err))
		return err
	}

	// Get video stream
	videoStream := probeInfo.GetPrimaryVideoStream()
	if videoStream == nil {
		s.updateAssetError(ctx, assetID, "no video stream found")
		return fmt.Errorf("no video stream found")
	}

	// Get audio streams
	audioStreams := probeInfo.GetAudioStreams()
	if len(audioStreams) == 0 {
		s.updateAssetError(ctx, assetID, "no audio streams found")
		return fmt.Errorf("no audio streams found")
	}

	// Determine video codec - always use H.264 for compatibility
	videoCodec := "h264"
	if videoStream.CodecName == "hevc" || videoStream.CodecName == "h265" {
		// We'll transcode HEVC to H.264
		videoCodec = "h264"
	}

	// Build variant configurations
	variants := []VariantConfig{
		{Name: "v0", Resolution: "1920x1080", Bitrate: "6000k", Maxrate: "7200k", Bufsize: "12000k"},
		{Name: "v1", Resolution: "1280x720", Bitrate: "3500k", Maxrate: "4200k", Bufsize: "7000k"},
		{Name: "v2", Resolution: "854x480", Bitrate: "1800k", Maxrate: "2160k", Bufsize: "3600k"},
	}

	// Build audio track configurations
	audioTracks := []AudioTrackConfig{}
	for i, audioStream := range audioStreams {
		lang := audioStream.Language
		if lang == "" {
			lang = "und" // undefined
		}
		name := audioStream.Title
		if name == "" {
			name = fmt.Sprintf("Audio %d", i+1)
		}
		defaultTrack := false
		if audioStream.Default != nil && *audioStream.Default == 1 {
			defaultTrack = true
		}
		audioTracks = append(audioTracks, AudioTrackConfig{
			Index:    audioStream.Index,
			Language: lang,
			Name:     name,
			Default:  defaultTrack,
		})
	}

	// Build HLS options
	hlsOpts := HLSOptions{
		InputPath:    asset.InputPath,
		OutputDir:    asset.HLSRootPath,
		SegmentTime:  4,
		PlaylistType: "vod",
		SegmentType:  "fmp4",
		VideoCodec:   videoCodec,
		AudioCodec:   "aac",
		Variants:     variants,
		AudioTracks:  audioTracks,
	}

	// Run transcoding
	if err := s.Transcoder.BuildHLSPackage(ctx, hlsOpts); err != nil {
		s.updateAssetError(ctx, assetID, fmt.Sprintf("transcoding failed: %v", err))
		return err
	}

	// Validate master playlist
	masterPath := filepath.Join(asset.HLSRootPath, "master.m3u8")
	masterPlaylist, err := s.playlistSvc.ValidateMasterPlaylist(masterPath)
	if err != nil {
		s.updateAssetError(ctx, assetID, fmt.Sprintf("playlist validation failed: %v", err))
		return err
	}

	// Extract metadata from playlist
	var duration *int
	if len(masterPlaylist.Variants) > 0 {
		// Try to get duration from first variant's media playlist
		variantPath := filepath.Join(asset.HLSRootPath, masterPlaylist.Variants[0].URI)
		if mediaPlaylist, err := s.playlistSvc.ValidateMediaPlaylist(variantPath); err == nil {
			if len(mediaPlaylist.Segments) > 0 {
				// Calculate approximate duration from segments
				totalDuration := 0.0
				for _, seg := range mediaPlaylist.Segments {
					if seg != nil {
						totalDuration += seg.Duration
					}
				}
				dur := int(totalDuration)
				duration = &dur
			}
		}
	}

	// Update asset as ready
	_, err = s.db.ExecContext(ctx, `
		UPDATE hls_assets 
		SET status = 'ready', duration_seconds = $1, video_codec = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3
	`, duration, videoCodec, assetID)
	if err != nil {
		return fmt.Errorf("failed to update asset status: %w", err)
	}

	return nil
}

func (s *Service) updateAssetError(ctx context.Context, assetID uuid.UUID, errorMsg string) {
	s.db.ExecContext(ctx, `
		UPDATE hls_assets 
		SET status = 'failed', error_message = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`, errorMsg, assetID)
}

// GetAsset returns an HLS asset by ID
func (s *Service) GetAsset(ctx context.Context, assetID uuid.UUID) (*HLSAsset, error) {
	var asset HLSAsset
	var audioCodecsJSON, subtitleLangsJSON []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT id, media_file_id, input_path, hls_root_path, status, duration_seconds,
		       video_codec, audio_codecs, subtitle_languages, error_message, created_at, updated_at
		FROM hls_assets WHERE id = $1
	`, assetID).Scan(
		&asset.ID, &asset.MediaFileID, &asset.InputPath, &asset.HLSRootPath,
		&asset.Status, &asset.Duration, &asset.VideoCodec,
		&audioCodecsJSON, &subtitleLangsJSON, &asset.ErrorMessage,
		&asset.CreatedAt, &asset.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Unmarshal JSONB arrays
	if len(audioCodecsJSON) > 0 {
		json.Unmarshal(audioCodecsJSON, &asset.AudioCodecs)
	}
	if len(subtitleLangsJSON) > 0 {
		json.Unmarshal(subtitleLangsJSON, &asset.SubtitleLangs)
	}

	return &asset, nil
}

// GetAssetByMediaFileID returns an HLS asset by media file ID
func (s *Service) GetAssetByMediaFileID(ctx context.Context, mediaFileID uuid.UUID) (*HLSAsset, error) {
	var asset HLSAsset
	var audioCodecsJSON, subtitleLangsJSON []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT id, media_file_id, input_path, hls_root_path, status, duration_seconds,
		       video_codec, audio_codecs, subtitle_languages, error_message, created_at, updated_at
		FROM hls_assets WHERE media_file_id = $1
	`, mediaFileID).Scan(
		&asset.ID, &asset.MediaFileID, &asset.InputPath, &asset.HLSRootPath,
		&asset.Status, &asset.Duration, &asset.VideoCodec,
		&audioCodecsJSON, &subtitleLangsJSON, &asset.ErrorMessage,
		&asset.CreatedAt, &asset.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Unmarshal JSONB arrays
	if len(audioCodecsJSON) > 0 {
		json.Unmarshal(audioCodecsJSON, &asset.AudioCodecs)
	}
	if len(subtitleLangsJSON) > 0 {
		json.Unmarshal(subtitleLangsJSON, &asset.SubtitleLangs)
	}

	return &asset, nil
}

// GetMasterPlaylistPath returns the path to the master playlist
func (s *Service) GetMasterPlaylistPath(assetID uuid.UUID) string {
	return filepath.Join(s.hlsRootPath, assetID.String(), "master.m3u8")
}

// GetVariantPlaylistPath returns the path to a variant playlist
func (s *Service) GetVariantPlaylistPath(assetID uuid.UUID, variantName string) string {
	return filepath.Join(s.hlsRootPath, assetID.String(), variantName, "index.m3u8")
}

// GetSegmentPath returns the path to a segment file
func (s *Service) GetSegmentPath(assetID uuid.UUID, variantName, segmentName string) string {
	return filepath.Join(s.hlsRootPath, assetID.String(), variantName, segmentName)
}

// FileExists checks if a file exists
func (s *Service) FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
