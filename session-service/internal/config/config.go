package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL string
	RedisAddr   string

	KafkaBrokers []string
	KafkaTopic   string

	SessionPresenceTTL time.Duration
	SessionIdleTimeout time.Duration

	OutboxBatch    int32
	OutboxInterval time.Duration

	ExpireBatch    int32
	ExpireInterval time.Duration
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func durationEnv(key string, def time.Duration) time.Duration {
	s := os.Getenv(key)
	if s == "" {
		return def
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return def
	}
	return d
}

func int32Env(key string, def int32) int32 {
	s := os.Getenv(key)
	if s == "" {
		return def
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return def
	}
	return int32(n)
}

func Load() Config {
	brokers := strings.Split(getenv("KAFKA_BROKERS", "localhost:9092"), ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}
	return Config{
		DatabaseURL: getenv("DATABASE_URL", "postgres://sessions:sessions@localhost:5432/sessions?sslmode=disable"),
		RedisAddr:   getenv("REDIS_ADDR", "localhost:6379"),

		KafkaBrokers: brokers,
		KafkaTopic:   getenv("KAFKA_TOPIC", "session.events"),

		SessionPresenceTTL: durationEnv("SESSION_PRESENCE_TTL", 2*time.Minute),
		SessionIdleTimeout: durationEnv("SESSION_IDLE_TIMEOUT", 15*time.Minute),

		OutboxBatch:    int32Env("OUTBOX_BATCH_SIZE", 50),
		OutboxInterval: durationEnv("OUTBOX_POLL_INTERVAL", time.Second),

		ExpireBatch:    int32Env("EXPIRE_BATCH_SIZE", 50),
		ExpireInterval: durationEnv("EXPIRE_POLL_INTERVAL", 5*time.Second),
	}
}
