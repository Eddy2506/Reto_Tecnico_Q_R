package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	JWTSecret       string
	JWTIssuer       string
	JWTTTL          time.Duration
	NodeAPIURL      string
	NodeHTTPTimeout time.Duration
	AuthUsername    string
	AuthPassword    string
}

func Load() Config {
	ttlMin := envInt("JWT_TTL_MINUTES", 60)
	timeoutMs := envInt("NODE_HTTP_TIMEOUT_MS", 10000)

	return Config{
		Port:            env("PORT", "8080"),
		JWTSecret:       env("JWT_SECRET", "change-me-in-production-use-long-random-string"),
		JWTIssuer:       env("JWT_ISSUER", "matrix-pipeline"),
		JWTTTL:          time.Duration(ttlMin) * time.Minute,
		NodeAPIURL:      env("NODE_API_URL", "http://localhost:3000"),
		NodeHTTPTimeout: time.Duration(timeoutMs) * time.Millisecond,
		AuthUsername:    env("AUTH_USERNAME", "demo"),
		AuthPassword:    env("AUTH_PASSWORD", "demo1234"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
