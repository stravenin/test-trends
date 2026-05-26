package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	DefaultHTTPAddr         = ":8080"
	DefaultRabbitURL        = "amqp://guest:guest@rabbitmq:5672/"
	DefaultRabbitExchange   = "search.events"
	DefaultRabbitQueue      = "search.trends"
	DefaultRabbitRoutingKey = "search.query"
	DefaultRabbitDLX        = "search.events.dlx"
	DefaultRabbitDLQ        = "search.trends.dlq"
	DefaultPostgresDSN      = "postgres://trends:trends@postgres:5432/trends?sslmode=disable"
	DefaultMigrationsDir    = "migrations"
)

type Config struct {
	HTTPAddr string

	RabbitMQURL        string
	RabbitMQExchange   string
	RabbitMQQueue      string
	RabbitMQRoutingKey string
	RabbitMQDLX        string
	RabbitMQDLQ        string

	PostgresDSN   string
	MigrationsDir string

	WindowSeconds    int
	BucketSeconds    int
	SnapshotInterval time.Duration
	MaxTop           int

	AntiAbuseSessionLimit int
	AntiAbuseUserLimit    int
	AntiAbuseIPLimit      int
	AntiAbuseWindow       time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:              getenv("HTTP_ADDR", DefaultHTTPAddr),
		RabbitMQURL:           getenv("RABBITMQ_URL", DefaultRabbitURL),
		RabbitMQExchange:      getenv("RABBITMQ_EXCHANGE", DefaultRabbitExchange),
		RabbitMQQueue:         getenv("RABBITMQ_QUEUE", DefaultRabbitQueue),
		RabbitMQRoutingKey:    getenv("RABBITMQ_ROUTING_KEY", DefaultRabbitRoutingKey),
		RabbitMQDLX:           getenv("RABBITMQ_DLX", DefaultRabbitDLX),
		RabbitMQDLQ:           getenv("RABBITMQ_DLQ", DefaultRabbitDLQ),
		PostgresDSN:           getenv("POSTGRES_DSN", DefaultPostgresDSN),
		MigrationsDir:         getenv("MIGRATIONS_DIR", DefaultMigrationsDir),
		WindowSeconds:         300,
		BucketSeconds:         5,
		SnapshotInterval:      2 * time.Second,
		MaxTop:                100,
		AntiAbuseSessionLimit: 3,
		AntiAbuseUserLimit:    5,
		AntiAbuseIPLimit:      20,
		AntiAbuseWindow:       30 * time.Second,
	}

	var err error
	if cfg.WindowSeconds, err = getenvInt("WINDOW_SECONDS", cfg.WindowSeconds); err != nil {
		return Config{}, err
	}
	if cfg.BucketSeconds, err = getenvInt("BUCKET_SECONDS", cfg.BucketSeconds); err != nil {
		return Config{}, err
	}
	if cfg.SnapshotInterval, err = getenvDuration("SNAPSHOT_INTERVAL", cfg.SnapshotInterval); err != nil {
		return Config{}, err
	}
	if cfg.MaxTop, err = getenvInt("MAX_TOP", cfg.MaxTop); err != nil {
		return Config{}, err
	}
	if cfg.AntiAbuseSessionLimit, err = getenvInt("ANTI_ABUSE_SESSION_LIMIT", cfg.AntiAbuseSessionLimit); err != nil {
		return Config{}, err
	}
	if cfg.AntiAbuseUserLimit, err = getenvInt("ANTI_ABUSE_USER_LIMIT", cfg.AntiAbuseUserLimit); err != nil {
		return Config{}, err
	}
	if cfg.AntiAbuseIPLimit, err = getenvInt("ANTI_ABUSE_IP_LIMIT", cfg.AntiAbuseIPLimit); err != nil {
		return Config{}, err
	}
	if cfg.AntiAbuseWindow, err = getenvDuration("ANTI_ABUSE_WINDOW", cfg.AntiAbuseWindow); err != nil {
		return Config{}, err
	}

	if cfg.BucketSeconds <= 0 {
		return Config{}, fmt.Errorf("BUCKET_SECONDS must be positive")
	}
	if cfg.WindowSeconds <= 0 {
		return Config{}, fmt.Errorf("WINDOW_SECONDS must be positive")
	}
	if cfg.WindowSeconds%cfg.BucketSeconds != 0 {
		return Config{}, fmt.Errorf("WINDOW_SECONDS must be divisible by BUCKET_SECONDS")
	}
	if cfg.MaxTop <= 0 {
		return Config{}, fmt.Errorf("MAX_TOP must be positive")
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getenvInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	return parsed, nil
}

func getenvDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	return parsed, nil
}
