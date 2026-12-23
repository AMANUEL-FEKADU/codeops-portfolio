package main

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

const defaultMaxUploadBytes int64 = 5 << 20 // 5 MB (Day 64)

// config holds runtime settings loaded strictly from environment variables (Days 70 & 73).
type config struct {
	Port           string
	Env            string
	JWTSecret      string
	AllowedOrigins []string
	UploadDir      string
	MaxUploadBytes int64
}

func loadConfig() (config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return config{}, errors.New("JWT_SECRET is required")
	}

	rawOrigins := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS"))
	if rawOrigins == "" {
		return config{}, errors.New("ALLOWED_ORIGINS is required")
	}

	var origins []string
	for _, part := range strings.Split(rawOrigins, ",") {
		o := strings.TrimSpace(part)
		if o != "" && o != "*" {
			origins = append(origins, o)
		}
	}
	if len(origins) == 0 {
		return config{}, errors.New("ALLOWED_ORIGINS must contain at least one exact origin")
	}

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	maxUpload := defaultMaxUploadBytes
	if raw := os.Getenv("MAX_UPLOAD_BYTES"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			return config{}, errors.New("MAX_UPLOAD_BYTES must be a positive integer")
		}
		maxUpload = parsed
	}

	return config{
		Port:           port,
		Env:            env,
		JWTSecret:      secret,
		AllowedOrigins: origins,
		UploadDir:      uploadDir,
		MaxUploadBytes: maxUpload,
	}, nil
}
