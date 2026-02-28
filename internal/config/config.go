package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort         string
	PostgresDSN        string
	RedisAddr          string
	RedisPassword      string
	RedisDB            int
	JobQueueName       string
	DeadLetterQueue    string
	WorkerConcurrency  int
	WorkerPollTimeout  time.Duration
	JobMaxRetries      int
	ShutdownTimeout    time.Duration
	JobProcessDuration time.Duration
	LogLevel           string
}

func Load() (*Config, error) {
	redisDB, err := getInt("REDIS_DB", 0)
	if err != nil {
		return nil, fmt.Errorf("parse REDIS_DB: %w", err)
	}

	concurrency, err := getInt("WORKER_CONCURRENCY", 5)
	if err != nil {
		return nil, fmt.Errorf("parse WORKER_CONCURRENCY: %w", err)
	}

	pollTimeoutSec, err := getInt("WORKER_POLL_TIMEOUT_SEC", 2)
	if err != nil {
		return nil, fmt.Errorf("parse WORKER_POLL_TIMEOUT_SEC: %w", err)
	}

	maxRetries, err := getInt("JOB_MAX_RETRIES", 3)
	if err != nil {
		return nil, fmt.Errorf("parse JOB_MAX_RETRIES: %w", err)
	}

	shutdownSec, err := getInt("SHUTDOWN_TIMEOUT_SEC", 10)
	if err != nil {
		return nil, fmt.Errorf("parse SHUTDOWN_TIMEOUT_SEC: %w", err)
	}

	processSec, err := getInt("JOB_PROCESS_DURATION_SEC", 2)
	if err != nil {
		return nil, fmt.Errorf("parse JOB_PROCESS_DURATION_SEC: %w", err)
	}

	cfg := &Config{
		ServerPort:         getString("SERVER_PORT", "8080"),
		PostgresDSN:        getString("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/jobsdb?sslmode=disable"),
		RedisAddr:          getString("REDIS_ADDR", "localhost:6379"),
		RedisPassword:      getString("REDIS_PASSWORD", ""),
		RedisDB:            redisDB,
		JobQueueName:       getString("JOB_QUEUE_NAME", "jobs:queue"),
		DeadLetterQueue:    getString("DEAD_LETTER_QUEUE_NAME", "jobs:dlq"),
		WorkerConcurrency:  concurrency,
		WorkerPollTimeout:  time.Duration(pollTimeoutSec) * time.Second,
		JobMaxRetries:      maxRetries,
		ShutdownTimeout:    time.Duration(shutdownSec) * time.Second,
		JobProcessDuration: time.Duration(processSec) * time.Second,
		LogLevel:           getString("LOG_LEVEL", "info"),
	}

	return cfg, nil
}

func getString(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return defaultValue
}

func getInt(key string, defaultValue int) (int, error) {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	return parsed, nil
}
