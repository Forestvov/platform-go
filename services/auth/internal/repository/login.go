package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (p *PostgresAuthRepository) FindForLogin(
	ctx context.Context,
	email string,
) (domain.User, error) {
	const op = "repository.PostgresAuthRepository.FindForLogin"

	var user domain.User
	var accountStatus string
	var emailVerifiedAt pgtype.Timestamptz
	var lockedUntil pgtype.Timestamptz
	var roles []string

	err := p.pool.QueryRow(ctx, `
		SELECT
			u.id,
			u.email,
			u.password_hash,
			u.account_status,
			u.email_verified_at,
			u.failed_logins,
			u.locked_until,
			COALESCE(
				array_agg(r.name ORDER BY r.name)
					FILTER (WHERE r.name IS NOT NULL),
				'{}'::text[]
			)
		FROM users u
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles r ON r.id = ur.role_id
		WHERE u.email = $1
		GROUP BY u.id
	`, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&accountStatus,
		&emailVerifiedAt,
		&user.FailedLogins,
		&lockedUntil,
		&roles,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf("%s: %w", op, domain.ErrUserNotFound)
		}
		return domain.User{}, fmt.Errorf("%s: query user: %w", op, err)
	}

	user.AccountStatus = domain.AccountStatus(accountStatus)
	user.Roles = roles

	if emailVerifiedAt.Valid {
		value := emailVerifiedAt.Time
		user.EmailVerifiedAt = &value
	}
	if lockedUntil.Valid {
		value := lockedUntil.Time
		user.LockedUntil = &value
	}

	return user, nil
}
