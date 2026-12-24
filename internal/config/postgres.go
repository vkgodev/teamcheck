package config

import (
	"errors"
	"time"
)

type PostgresConfig struct {
	Host            string        `env:"POSTGRES_HOST" envDefault:"localhost"`
	Port            int           `env:"POSTGRES_PORT" env-required:"true"`
	User            string        `env:"POSTGRES_USER" env-required:"true"`
	Password        string        `env:"POSTGRES_PASSWORD" env-required:"true"`
	Name            string        `env:"POSTGRES_NAME" env-required:"true"`
	SSL             string        `env:"POSTGRES_SSL" env-required:"true"`
	MaxConns        int32         `env:"POSTGRES_MAX_CONNECTIONS" envDefault:"10"`
	MinConns        int32         `env:"POSTGRES_MIN_CONNECTIONS" envDefault:"2"`
	MinIdleConns    int32         `env:"POSTGRES_MIN_IDLE_CONNECTIONS" envDefault:"2"`
	MaxConnLifetime time.Duration `env:"POSTGRES_MAX_CONNECTION_LIFETIME" envDefault:"1h"`
	MaxConnIdleTime time.Duration `env:"POSTGRES_MAX_CONN_IDLE_TIME" envDefault:"30m"`
}

func (p PostgresConfig) Validate() error {
	if p.Host == "" {
		return errors.New("postgres host is required")
	}
	if p.Port < 1 || p.Port > 65535 {
		return errors.New("postgres port must be between 1 and 65535")
	}
	if p.User == "" {
		return errors.New("postgres user is required")
	}
	if p.Password == "" {
		return errors.New("postgres password is required")
	}
	if p.Name == "" {
		return errors.New("postgres db name is required")
	}

	switch p.SSL {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		return errors.New("invalid postgres sslmode")
	}

	if p.MaxConns <= 0 || p.MaxConns > 100 {
		return errors.New("postgres max connections must be between 1 and 100")
	}
	if p.MinConns < 0 || p.MinConns > p.MaxConns {
		return errors.New("postgres min connections must be between 0 and max connections")
	}
	if p.MinIdleConns < 0 || p.MinIdleConns > p.MaxConns {
		return errors.New("postgres min idle connections must be between 0 and max connections")
	}
	if p.MaxConnLifetime <= 0 {
		return errors.New("postgres max connection lifetime must be positive")
	}
	if p.MaxConnIdleTime <= 0 {
		return errors.New("postgres max connection idle time must be positive")
	}

	return nil
}
