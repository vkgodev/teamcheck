package config

import (
	"errors"
	"time"
)

type JWTConfig struct {
	Secret          string        `env:"JWT_SECRET" env-required:"true"`
	Issuer          string        `env:"JWT_ISSUER" envDefault:"teamcheck-auth"`
	AccessTokenTTL  time.Duration `env:"ACCESS_TOKEN_TTL" envDefault:"15m"`
	RefreshTokenTTL time.Duration `env:"REFRESH_TOKEN_TTL" envDefault:"168h"`
}

func (j JWTConfig) Validate() error {
	if len(j.Secret) < 32 {
		return errors.New("jwt secret must be at least 32 characters")
	}
	if j.Issuer == "" {
		return errors.New("jwt issuer is required")
	}
	if j.AccessTokenTTL <= 0 {
		return errors.New("access token ttl must be positive")
	}
	if j.RefreshTokenTTL <= j.AccessTokenTTL {
		return errors.New("refresh token ttl must be greater than access token ttl")
	}
	return nil
}
