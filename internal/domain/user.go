package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID
	CompanyID      uuid.UUID
	FirstName      string
	LastName       string
	Email          string
	Phone          string
	PasswordHash   string
	IsActive       bool
	IsAdmin        bool // Суперпользователь платформы
	IsCompanyAdmin bool // Админ компании
	DepartmentID   *uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

func (u User) HasActive() bool {
	return u.IsActive && u.DeletedAt == nil
}

func (u User) IsEmployeeCompany(companyID uuid.UUID) bool {
	return u.CompanyID == companyID
}

func (u User) IsEmployeeCompanyAdmin(companyID uuid.UUID) bool {
	return u.CompanyID == companyID && u.IsCompanyAdmin
}
