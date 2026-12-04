package config

import (
	"errors"
	"os"
)

type Config struct {
	DBURL    string
	RedisURL string
}

type LogConfig struct {
	LogLevel string
}

// TODO - decide on config shape
func Load() (*Config, error) {
	var config Config

	dbURL := os.Getenv("DATABASE_URL")
	redisURL := os.Getenv("REDIS_URL")

	if dbURL == "" {
		return nil, errors.New("DATABASE_URL is empty")
	}
	if redisURL == "" {
		return nil, errors.New("REDIS_URL is empty")
	}

	config.DBURL = dbURL
	config.RedisURL = redisURL
	return &config, nil
}

func LoadLogger() *LogConfig {
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "WARN"
	}

	return &LogConfig{
		LogLevel: logLevel,
	}
}
