package hls

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/grafov/m3u8"
)

// PlaylistService handles m3u8 playlist operations
type PlaylistService struct{}

// NewPlaylistService creates a new playlist service
func NewPlaylistService() *PlaylistService {
	return &PlaylistService{}
}

// ValidateMasterPlaylist validates a master playlist file
func (ps *PlaylistService) ValidateMasterPlaylist(playlistPath string) (*m3u8.MasterPlaylist, error) {
	file, err := os.Open(playlistPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open playlist: %w", err)
	}
	defer file.Close()

	playlist, listType, err := m3u8.DecodeFrom(file, true)
	if err != nil {
		return nil, fmt.Errorf("failed to decode playlist: %w", err)
	}

	if listType != m3u8.MASTER {
		return nil, fmt.Errorf("expected master playlist, got %v", listType)
	}

	masterPlaylist, ok := playlist.(*m3u8.MasterPlaylist)
	if !ok {
		return nil, fmt.Errorf("failed to cast to master playlist")
	}

	// Validate required fields
	version := masterPlaylist.Version()
	if version < 6 {
		return nil, fmt.Errorf("playlist version %d is too low, need at least 6", version)
	}

	// Check for independent segments
	if !masterPlaylist.IndependentSegments() {
		return nil, fmt.Errorf("playlist missing EXT-X-INDEPENDENT-SEGMENTS")
	}

	// Validate variants
	for i, variant := range masterPlaylist.Variants {
		if variant.URI == "" {
			return nil, fmt.Errorf("variant %d missing URI", i)
		}
		if variant.Bandwidth <= 0 {
			return nil, fmt.Errorf("variant %d has invalid bandwidth", i)
		}
		if variant.Codecs == "" {
			return nil, fmt.Errorf("variant %d missing CODECS", i)
		}
	}

	return masterPlaylist, nil
}

// ValidateMediaPlaylist validates a media playlist file
func (ps *PlaylistService) ValidateMediaPlaylist(playlistPath string) (*m3u8.MediaPlaylist, error) {
	file, err := os.Open(playlistPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open playlist: %w", err)
	}
	defer file.Close()

	playlist, listType, err := m3u8.DecodeFrom(file, true)
	if err != nil {
		return nil, fmt.Errorf("failed to decode playlist: %w", err)
	}

	if listType != m3u8.MEDIA {
		return nil, fmt.Errorf("expected media playlist, got %v", listType)
	}

	mediaPlaylist, ok := playlist.(*m3u8.MediaPlaylist)
	if !ok {
		return nil, fmt.Errorf("failed to cast to media playlist")
	}

	// Validate VOD requirements
	targetDuration := mediaPlaylist.TargetDuration
	if targetDuration <= 0 {
		return nil, fmt.Errorf("media playlist missing target duration")
	}

	// For VOD, check for ENDLIST
	if !mediaPlaylist.Closed {
		return nil, fmt.Errorf("VOD playlist missing EXT-X-ENDLIST")
	}

	return mediaPlaylist, nil
}

// SavePlaylist saves a playlist to disk
func (ps *PlaylistService) SavePlaylist(playlist m3u8.Playlist, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	buf := playlist.Encode()
	if buf == nil {
		return fmt.Errorf("failed to encode playlist")
	}

	if _, err := file.Write(buf.Bytes()); err != nil {
		return fmt.Errorf("failed to write playlist: %w", err)
	}

	return nil
}

// GetCodecString generates a CODECS string for a variant
func GetCodecString(videoCodec, audioCodec string) string {
	var codecs []string

	// Video codec
	switch strings.ToLower(videoCodec) {
	case "h264", "avc", "avc1":
		codecs = append(codecs, "avc1.640028") // H.264 High Profile Level 4.0
	case "hevc", "h265", "hev1", "hvc1":
		codecs = append(codecs, "hev1.1.6.L120.B0") // HEVC Main Profile Level 4.0
	}

	// Audio codec
	switch strings.ToLower(audioCodec) {
	case "aac":
		codecs = append(codecs, "mp4a.40.2") // AAC-LC
	case "ac3":
		codecs = append(codecs, "ac-3")
	case "eac3":
		codecs = append(codecs, "ec-3")
	}

	return strings.Join(codecs, ",")
}

// ParseResolution parses a resolution string like "1920x1080" into width and height
func ParseResolution(res string) (width, height int, err error) {
	parts := strings.Split(res, "x")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid resolution format: %s", res)
	}

	width, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid width: %w", err)
	}

	height, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid height: %w", err)
	}

	return width, height, nil
}

// GenerateMasterPlaylist generates a master playlist from variant playlists
func GenerateMasterPlaylist(outputDir string, variants []VariantConfig, audioTracks []AudioTrackConfig, videoCodec, audioCodec string) error {
	// Create master playlist
	masterPlaylist := m3u8.NewMasterPlaylist()
	masterPlaylist.SetVersion(6)
	masterPlaylist.SetIndependentSegments(true)

	// Process each variant
	for i, variant := range variants {
		variantPath := filepath.Join(outputDir, variant.Name, "index.m3u8")

		// Check if variant playlist exists
		if _, err := os.Stat(variantPath); os.IsNotExist(err) {
			continue // Skip if variant doesn't exist yet
		}

		// Try to read variant playlist to get actual bandwidth
		var bandwidth uint32 = 1000000 // Default 1Mbps
		var resolution string = variant.Resolution

		if mediaPlaylist, err := readMediaPlaylist(variantPath); err == nil {
			// Calculate bandwidth from segments if available
			if len(mediaPlaylist.Segments) > 0 {
				// Estimate bandwidth from segment sizes (rough estimate)
				totalSize := uint64(0)
				for _, seg := range mediaPlaylist.Segments {
					if seg != nil {
						// Estimate: segment size * 8 bits / segment duration
						// This is a rough estimate, actual bandwidth would need segment file sizes
						totalSize += 100000 // Placeholder: 100KB per segment estimate
					}
				}
				if len(mediaPlaylist.Segments) > 0 && mediaPlaylist.TargetDuration > 0 {
					bandwidth = uint32(totalSize * 8 / uint64(len(mediaPlaylist.Segments)) / uint64(mediaPlaylist.TargetDuration))
				}
			}

			// Get resolution from variant config or estimate from playlist
			if resolution == "" && mediaPlaylist.Segments != nil && len(mediaPlaylist.Segments) > 0 {
				// Try to extract from variant name or use default
				resolution = "1920x1080" // Default fallback
			}
		}

		// Parse bitrate from variant config if available
		if variant.Bitrate != "" && variant.Bitrate != "0" {
			// Parse bitrate string like "6000k" or "6000000"
			bitrateStr := strings.ToLower(variant.Bitrate)
			if strings.HasSuffix(bitrateStr, "k") {
				if kbps, err := strconv.ParseUint(strings.TrimSuffix(bitrateStr, "k"), 10, 32); err == nil {
					bandwidth = uint32(kbps * 1000) // Convert kbps to bps
				}
			} else if strings.HasSuffix(bitrateStr, "m") {
				if mbps, err := strconv.ParseUint(strings.TrimSuffix(bitrateStr, "m"), 10, 32); err == nil {
					bandwidth = uint32(mbps * 1000000) // Convert Mbps to bps
				}
			} else {
				if bps, err := strconv.ParseUint(bitrateStr, 10, 32); err == nil {
					bandwidth = uint32(bps)
				}
			}
		}

		// Generate codecs string
		codecs := GetCodecString(videoCodec, audioCodec)

		// Create variant URI (relative to master playlist location)
		variantURI := fmt.Sprintf("%s/index.m3u8", variant.Name)

		// Parse resolution for variant
		var width, height int
		if resolution != "" {
			if w, h, err := ParseResolution(resolution); err == nil {
				width, height = w, h
			}
		}

		// Add variant to master playlist
		variantEntry := &m3u8.Variant{
			URI: variantURI,
			VariantParams: m3u8.VariantParams{
				Bandwidth: bandwidth,
				Codecs:    codecs,
			},
		}
		if width > 0 && height > 0 {
			variantEntry.Resolution = fmt.Sprintf("%dx%d", width, height)
		}

		// Set default variant name (first one)
		if i == 0 {
			variantEntry.Name = "default"
		}

		masterPlaylist.Variants = append(masterPlaylist.Variants, variantEntry)
	}

	// If no variants found, create a minimal one pointing to v0
	if len(masterPlaylist.Variants) == 0 && len(variants) > 0 {
		variant := variants[0]
		codecs := GetCodecString(videoCodec, audioCodec)
		var width, height int
		if variant.Resolution != "" {
			if w, h, err := ParseResolution(variant.Resolution); err == nil {
				width, height = w, h
			}
		}
		if width == 0 || height == 0 {
			width, height = 1920, 1080 // Default fallback
		}

		variantEntry := &m3u8.Variant{
			URI: fmt.Sprintf("%s/index.m3u8", variant.Name),
			VariantParams: m3u8.VariantParams{
				Bandwidth:  1000000, // Default 1Mbps
				Codecs:     codecs,
				Resolution: fmt.Sprintf("%dx%d", width, height),
				Name:       "default",
			},
		}
		masterPlaylist.Variants = append(masterPlaylist.Variants, variantEntry)
	}

	// Save master playlist
	masterPath := filepath.Join(outputDir, "master.m3u8")
	ps := NewPlaylistService()
	return ps.SavePlaylist(masterPlaylist, masterPath)
}

// readMediaPlaylist reads and parses a media playlist file
func readMediaPlaylist(path string) (*m3u8.MediaPlaylist, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	playlist, listType, err := m3u8.DecodeFrom(file, true)
	if err != nil {
		return nil, err
	}

	if listType != m3u8.MEDIA {
		return nil, fmt.Errorf("expected media playlist, got %v", listType)
	}

	mediaPlaylist, ok := playlist.(*m3u8.MediaPlaylist)
	if !ok {
		return nil, fmt.Errorf("failed to cast to media playlist")
	}

	return mediaPlaylist, nil
}
