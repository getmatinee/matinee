package hls

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Transcoder handles FFmpeg-based HLS packaging
type Transcoder struct {
	FFmpegPath  string
	FFProbePath string
	OutputDir   string
}

// NewTranscoder creates a new transcoder instance
func NewTranscoder(ffmpegPath, ffprobePath, outputDir string) *Transcoder {
	if ffmpegPath == "" {
		ffmpegPath = "ffmpeg"
	}
	if ffprobePath == "" {
		ffprobePath = "ffprobe"
	}
	return &Transcoder{
		FFmpegPath:  ffmpegPath,
		FFProbePath: ffprobePath,
		OutputDir:   outputDir,
	}
}

// HLSOptions configures HLS packaging
type HLSOptions struct {
	InputPath      string
	OutputDir      string
	SegmentTime    int    // Segment duration in seconds (default: 4)
	PlaylistType   string // "vod" or "live" (default: "vod")
	SegmentType    string // "fmp4" or "ts" (default: "fmp4")
	VideoCodec     string // "h264" or "hevc" (default: "h264")
	AudioCodec     string // "aac" (default: "aac")
	Variants       []VariantConfig
	AudioTracks    []AudioTrackConfig
	SubtitleTracks []SubtitleTrackConfig
}

// VariantConfig defines a video quality variant
type VariantConfig struct {
	Name       string // e.g., "v0", "v1"
	Resolution string // e.g., "1920x1080", "1280x720"
	Bitrate    string // e.g., "6000k"
	Maxrate    string // e.g., "7200k"
	Bufsize    string // e.g., "12000k"
}

// AudioTrackConfig defines an audio track
type AudioTrackConfig struct {
	Index    int
	Language string
	Name     string
	Default  bool
}

// SubtitleTrackConfig defines a subtitle track
type SubtitleTrackConfig struct {
	Index    int
	Language string
	Name     string
	Default  bool
	Forced   bool
}

// BuildHLSPackage creates an HLS package using FFmpeg
func (t *Transcoder) BuildHLSPackage(ctx context.Context, opts HLSOptions) error {
	// Ensure output directory exists
	if err := os.MkdirAll(opts.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Build FFmpeg command
	args := t.buildFFmpegArgs(opts)

	cmd := exec.CommandContext(ctx, t.FFmpegPath, args...)
	cmd.Stderr = os.Stderr // FFmpeg outputs progress to stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg failed: %w", err)
	}

	return nil
}

func (t *Transcoder) buildFFmpegArgs(opts HLSOptions) []string {
	args := []string{
		"-i", opts.InputPath,
		"-hide_banner",
		"-loglevel", "info",
	}

	// Video encoding settings
	videoCodec := opts.VideoCodec
	if videoCodec == "" {
		videoCodec = "h264"
	}

	// Determine which audio track to use (prefer default or first one)
	selectedAudioIndex := -1
	selectedAudioTrack := AudioTrackConfig{}
	if len(opts.AudioTracks) > 0 {
		// Find default track, or use first one
		for _, track := range opts.AudioTracks {
			if track.Default {
				selectedAudioIndex = track.Index
				selectedAudioTrack = track
				break
			}
		}
		// If no default, use first track
		if selectedAudioIndex == -1 {
			selectedAudioIndex = opts.AudioTracks[0].Index
			selectedAudioTrack = opts.AudioTracks[0]
		}
	}

	audioCodec := opts.AudioCodec
	if audioCodec == "" {
		audioCodec = "aac"
	}

	// Build variant mappings for var_stream_map
	varStreamMap := []string{}

	// Add video variants with muxed audio (map video + audio together for each variant)
	for i := range opts.Variants {
		// Map video
		args = append(args, "-map", "0:v:0")
		args = append(args, "-c:v:"+fmt.Sprintf("%d", i), getVideoEncoder(videoCodec))

		variant := opts.Variants[i]
		if variant.Resolution != "" {
			args = append(args, "-vf:"+fmt.Sprintf("%d", i), fmt.Sprintf("scale=%s:force_original_aspect_ratio=decrease", variant.Resolution))
		}

		if variant.Bitrate != "" {
			args = append(args, "-b:v:"+fmt.Sprintf("%d", i), variant.Bitrate)
		}
		if variant.Maxrate != "" {
			args = append(args, "-maxrate:"+fmt.Sprintf("%d", i), variant.Maxrate)
		}
		if variant.Bufsize != "" {
			args = append(args, "-bufsize:"+fmt.Sprintf("%d", i), variant.Bufsize)
		}

		// Video preset for quality/speed tradeoff
		switch videoCodec {
		case "h264":
			args = append(args, "-preset:"+fmt.Sprintf("%d", i), "medium", "-profile:v:"+fmt.Sprintf("%d", i), "high", "-level:"+fmt.Sprintf("%d", i), "4.0")
		case "hevc", "h265":
			args = append(args, "-preset:"+fmt.Sprintf("%d", i), "medium", "-profile:v:"+fmt.Sprintf("%d", i), "main")
		}

		// Force keyframes at segment boundaries
		segmentTime := opts.SegmentTime
		if segmentTime == 0 {
			segmentTime = 4
		}
		args = append(args, "-g:"+fmt.Sprintf("%d", i), fmt.Sprintf("%d", segmentTime*30)) // GOP size = segment duration * 30fps
		args = append(args, "-keyint_min:"+fmt.Sprintf("%d", i), fmt.Sprintf("%d", segmentTime*30))
		args = append(args, "-sc_threshold:"+fmt.Sprintf("%d", i), "0")

		// Map selected audio track to this variant (mux audio into video)
		if selectedAudioIndex >= 0 {
			args = append(args, "-map", fmt.Sprintf("0:%d", selectedAudioIndex))
			args = append(args, "-c:a:"+fmt.Sprintf("%d", i), audioCodec)
			args = append(args, "-b:a:"+fmt.Sprintf("%d", i), "192k")
			args = append(args, "-ac:"+fmt.Sprintf("%d", i), "2") // Stereo

			// Language metadata
			if selectedAudioTrack.Language != "" {
				args = append(args, "-metadata:s:a:"+fmt.Sprintf("%d", i), fmt.Sprintf("language=%s", selectedAudioTrack.Language))
			}
			if selectedAudioTrack.Name != "" {
				args = append(args, "-metadata:s:a:"+fmt.Sprintf("%d", i), fmt.Sprintf("title=%s", selectedAudioTrack.Name))
			}
			// For var_stream_map, include both video and audio when muxing
			varStreamMap = append(varStreamMap, fmt.Sprintf("v:%d a:%d", i, i))
		} else {
			// No audio, only video
			varStreamMap = append(varStreamMap, fmt.Sprintf("v:%d", i))
		}
	}

	// HLS output settings
	segmentTime := opts.SegmentTime
	if segmentTime == 0 {
		segmentTime = 4
	}

	playlistType := opts.PlaylistType
	if playlistType == "" {
		playlistType = "vod"
	}

	segmentType := opts.SegmentType
	if segmentType == "" {
		segmentType = "fmp4"
	}

	args = append(args,
		"-f", "hls",
		"-hls_time", fmt.Sprintf("%d", segmentTime),
		"-hls_playlist_type", playlistType,
		"-hls_segment_type", segmentType,
		"-hls_flags", "independent_segments+program_date_time",
		"-hls_list_size", "0", // Keep all segments in playlist (for event type, 0 = unlimited)
		"-master_pl_name", "master.m3u8",
	)

	// Build var_stream_map (only video variants, audio is muxed into each variant)
	if len(varStreamMap) > 0 {
		args = append(args, "-var_stream_map", strings.Join(varStreamMap, " "))
	}

	// Output pattern - FFmpeg will generate v0/index.m3u8, v1/index.m3u8, etc.
	outputPattern := filepath.Join(opts.OutputDir, "v%v", "index.m3u8")
	args = append(args, outputPattern)

	return args
}

func getVideoEncoder(codec string) string {
	switch codec {
	case "h264", "avc":
		return "libx264"
	case "hevc", "h265":
		return "libx265"
	default:
		return "libx264"
	}
}
