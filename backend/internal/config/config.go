package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port               string
	DatabasePath       string
	UploadPath         string
	MaxFileSize        int64
	AllowedMimeTypes   []string
	RateLimitPerMinute int
	DefaultExpiryHours int
	ServerHost         string
	FrontendHost       string
}

func Load() *Config {
	mimeTypesStr := getEnv("ALLOWED_MIME_TYPES", "*")
	mimeTypes := strings.Split(mimeTypesStr, ",")
	
	cfg := &Config{
		Port:               getEnv("PORT", "8080"),
		DatabasePath:       getEnv("DATABASE_PATH", "./data/files.db"),
		UploadPath:         getEnv("UPLOAD_PATH", "./uploads"),
		MaxFileSize:        int64(getEnvAsInt("MAX_FILE_SIZE", 100*1024*1024)), // 100MB
		AllowedMimeTypes:   mimeTypes,
		RateLimitPerMinute: getEnvAsInt("RATE_LIMIT_PER_MINUTE", 60), // 60 requests per minute
		DefaultExpiryHours: getEnvAsInt("DEFAULT_EXPIRY_HOURS", 2),   // 2 hours default
		ServerHost:         getEnv("SERVER_HOST", "http://localhost:8080"),
		FrontendHost:       getEnv("FRONTEND_HOST", "http://localhost:3000"),
	}
	
	if cfg.FrontendHost == "" {
		cfg.FrontendHost = "http://localhost:3000"
	}
	
	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
