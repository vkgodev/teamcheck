package domain

import (
	"time"

	"github.com/google/uuid"
)

// Company Организация
type Company struct {
	ID        uuid.UUID
	Name      string
	LogoPath  string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}
