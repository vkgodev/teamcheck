package config

import "errors"

type LogConfig struct {
	Level  string `env:"LOG_LEVEL" envDefault:"info"`
	Format string `env:"LOG_FORMAT" envDefault:"text"`
}

func (c LogConfig) Validate() error {
	switch c.Level {
	case "debug", "info", "warn", "error":
		// Валидный уровень, идем дальше
	default:
		return errors.New("invalid log level")
	}

	switch c.Format {
	case "text", "json":
	default:
		return errors.New("invalid log format")

	}

	return nil
}
