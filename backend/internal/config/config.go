package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DatabaseURL       string
	Port              string
	JWTSecret         string
	MediaPath         string
	CORSOrigin        string
	Debug             bool
	WriteNFO          bool
	TranscoderPath    string
	FFProbePath       string
	MetadataCachePath string
	HLSCachePath      string
	ProductName       string
}

func Load() *Config {
	return &Config{
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://goflix:goflix@localhost:5432/goflix?sslmode=disable"),
		Port:              getEnv("PORT", "8080"),
		JWTSecret:         getEnv("JWT_SECRET", "change-me-in-production"),
		MediaPath:         getEnv("MEDIA_PATH", "/media"),
		CORSOrigin:        getEnv("CORS_ORIGIN", "http://localhost:3000"),
		Debug:             getEnvAsBool("DEBUG", false),
		WriteNFO:          getEnvAsBool("WRITE_NFO_METADATA", false),
		TranscoderPath:    getEnv("TRANSCODER_PATH", "ffmpeg"),
		FFProbePath:       getEnv("FFPROBE_PATH", "ffprobe"),
		MetadataCachePath: getEnv("METADATA_CACHE_PATH", "/var/lib/goflix/metadata-cache"),
		HLSCachePath:      getEnv("HLS_CACHE_PATH", "/tmp/goflix-hls"),
		ProductName:       getEnv("PRODUCT_NAME", "goFlix"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	if parsed, err := strconv.ParseBool(val); err == nil {
		return parsed
	}
	switch strings.ToLower(val) {
	case "on", "yes", "y":
		return true
	case "off", "no", "n":
		return false
	default:
		return defaultValue
	}
}
