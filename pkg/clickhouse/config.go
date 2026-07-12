package clickhouse

import "os"

type Config struct {
	Addr     string
	Database string
	User     string
	Password string
}

func ConfigFromEnv() Config {
	return Config{
		Addr:     env("CLICKHOUSE_ADDR", "clickhouse:9000"),
		Database: env("CLICKHOUSE_DB", "auradns"),
		User:     env("CLICKHOUSE_USER", "auradns"),
		Password: env("CLICKHOUSE_PASSWORD", "auradns"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
