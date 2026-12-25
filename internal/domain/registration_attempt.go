package domain

import (
	"net/netip"
	"time"

	"github.com/google/uuid"
)

type ActivationAttempt struct {
	ID             uuid.UUID
	RegistrationID uuid.UUID
	IPAddress      *netip.Addr
	UserAgent      string
	Success        bool
	FailureReason  string
	AttemptedAt    time.Time
}
