package hls

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
)

// ProbeInfo contains detailed media information from ffprobe
type ProbeInfo struct {
	Format struct {
		Duration string `json:"duration"`
		Bitrate  string `json:"bitrate"`
	} `json:"format"`
	Streams []StreamInfo `json:"streams"`
}

// StreamInfo represents a single stream (video, audio, subtitle)
type StreamInfo struct {
	Index          int    `json:"index"`
	CodecType      string `json:"codec_type"` // "video", "audio", "subtitle"
	CodecName      string `json:"codec_name"`
	CodecLongName  string `json:"codec_long_name"`
	Width          *int   `json:"width"`
	Height         *int   `json:"height"`
	RFrameRate     string `json:"r_frame_rate"`
	Duration       string `json:"duration"`
	Bitrate        string `json:"bitrate"`
	Language       string `json:"tags.language,omitempty"`
	Title          string `json:"tags.title,omitempty"`
	Default        *int   `json:"disposition.default"`
	Forced         *int   `json:"disposition.forced"`
	Channels       *int   `json:"channels"`
	ChannelLayout  string `json:"channel_layout"`
	SampleRate     string `json:"sample_rate"`
	PixFmt         string `json:"pix_fmt"`
}

// ProbeMedia probes a media file using ffprobe and returns detailed information
func ProbeMedia(ffprobePath, filePath string) (*ProbeInfo, error) {
	if ffprobePath == "" {
		ffprobePath = "ffprobe"
	}

	args := []string{
		"-v", "error",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		"-show_chapters",
		filePath,
	}

	cmd := exec.Command(ffprobePath, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w (stderr: %s)", err, stderr.String())
	}

	var info ProbeInfo
	if err := json.Unmarshal(stdout.Bytes(), &info); err != nil {
		return nil, fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	return &info, nil
}

// GetVideoStreams returns all video streams from probe info
func (p *ProbeInfo) GetVideoStreams() []StreamInfo {
	var streams []StreamInfo
	for _, s := range p.Streams {
		if s.CodecType == "video" {
			streams = append(streams, s)
		}
	}
	return streams
}

// GetAudioStreams returns all audio streams from probe info
func (p *ProbeInfo) GetAudioStreams() []StreamInfo {
	var streams []StreamInfo
	for _, s := range p.Streams {
		if s.CodecType == "audio" {
			streams = append(streams, s)
		}
	}
	return streams
}

// GetSubtitleStreams returns all subtitle streams from probe info
func (p *ProbeInfo) GetSubtitleStreams() []StreamInfo {
	var streams []StreamInfo
	for _, s := range p.Streams {
		if s.CodecType == "subtitle" {
			streams = append(streams, s)
		}
	}
	return streams
}

// GetPrimaryVideoStream returns the first video stream
func (p *ProbeInfo) GetPrimaryVideoStream() *StreamInfo {
	videoStreams := p.GetVideoStreams()
	if len(videoStreams) > 0 {
		return &videoStreams[0]
	}
	return nil
}

// GetDefaultAudioStream returns the default audio stream, or the first one if none is marked default
func (p *ProbeInfo) GetDefaultAudioStream() *StreamInfo {
	audioStreams := p.GetAudioStreams()
	if len(audioStreams) == 0 {
		return nil
	}
	
	// Look for default stream
	for i := range audioStreams {
		if audioStreams[i].Default != nil && *audioStreams[i].Default == 1 {
			return &audioStreams[i]
		}
	}
	
	// Return first stream if no default
	return &audioStreams[0]
}


