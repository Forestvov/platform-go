package domain

import (
	"time"

	"github.com/google/uuid"
)

type AccountStatus string

const (
	AccountStatusActive  AccountStatus = "active"
	AccountStatusBlocked AccountStatus = "blocked"
)

type User struct {
	ID              uuid.UUID
	Email           string
	PasswordHash    string
	AccountStatus   AccountStatus
	EmailVerifiedAt *time.Time
	FailedLogins    int
	LockedUntil     *time.Time
	Roles           []string
}

type AuthenticatedUser struct {
	ID    uuid.UUID
	Roles []string
}
