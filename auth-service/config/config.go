package config

import "os"

type Config struct {
	DB_DSN string
}

func Load() *Config {
	return &Config{
		DB_DSN: os.Getenv("DB_DSN"),
	}
}
