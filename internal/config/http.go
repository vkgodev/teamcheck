package config

import (
	"errors"
	"time"
)

type HTTPConfig struct {
	Addr           string        `env:"HTTP_ADDR" envDefault:":8080"`
	ReadTimeout    time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout   time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"10s"`
	MaxHeaderBytes int
}

func (h HTTPConfig) Validate() error {
	if h.ReadTimeout <= 0 {
		return errors.New("read timeout must be positive")
	}
	if h.WriteTimeout <= 0 {
		return errors.New("write timeout must be positive")
	}
	if h.MaxHeaderBytes <= 0 {
		return errors.New("max header bytes must be positive")
	}
	if h.Addr == "" {
		return errors.New("addr is required")
	}

	return nil
}
