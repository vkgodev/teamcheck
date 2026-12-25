package domain

import (
	"time"

	"github.com/google/uuid"
)

// Register регистрация компании и админа
type Register struct {
	ID                    uuid.UUID
	CompanyName           string
	FirstName             string
	LastName              string
	Email                 string
	PasswordHash          string
	Token                 string
	VerificationCode      string
	VerificationExpiresAt time.Time
	CreatedAt             time.Time
	IsVerified            bool
}

// IsValid проверка возможно ли подтверждение регистрации для создания компании и пользователя
func (r Register) IsValid() bool {
	return !r.IsVerified && r.VerificationExpiresAt.After(time.Now().UTC())
}

func (r Register) GetCompanyAndUser(companyID, userID uuid.UUID, now time.Time) (Company, User, error) {
	company := Company{
		ID:        companyID,
		Name:      r.CompanyName,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	user := User{
		ID:             userID,
		CompanyID:      companyID,
		FirstName:      r.FirstName,
		LastName:       r.LastName,
		Email:          r.Email,
		PasswordHash:   r.PasswordHash,
		IsActive:       true,
		IsAdmin:        false,
		IsCompanyAdmin: true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	return company, user, nil
}
