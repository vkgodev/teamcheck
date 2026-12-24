package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

const (
	maxHeaderBytes = 1 << 20 // 1 MB
)

type Config struct {
	Log      LogConfig
	Postgres PostgresConfig
	HTTP     HTTPConfig
	JWT      JWTConfig
}

func New() (*Config, error) {
	_ = godotenv.Load()

	var cfg Config

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, err
	}

	if err := cfg.Log.Validate(); err != nil {
		return nil, err
	}

	if err := cfg.Postgres.Validate(); err != nil {
		return nil, err
	}

	cfg.HTTP.MaxHeaderBytes = maxHeaderBytes

	if err := cfg.HTTP.Validate(); err != nil {
		return nil, err
	}

	if err := cfg.JWT.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}
