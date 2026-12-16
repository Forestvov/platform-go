package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/google/uuid"
)

func (p *PostgresAuthRepository) RecordFailedLogin(
	ctx context.Context,
	userID uuid.UUID,
	maxAttempts int,
	lockoutDuration time.Duration,
) error {
	const op = "repository.PostgresAuthRepository.RecordFailedLogin"

	tag, err := p.pool.Exec(ctx, `
		UPDATE users
		SET
			failed_logins = CASE
				WHEN locked_until IS NOT NULL AND locked_until <= now() THEN 1
				ELSE failed_logins + 1
			END,
			locked_until = CASE
				WHEN locked_until IS NOT NULL AND locked_until > now()
					THEN locked_until
				WHEN (
					CASE
						WHEN locked_until IS NOT NULL AND locked_until <= now() THEN 1
						ELSE failed_logins + 1
					END
				) >= $2
					THEN now() + make_interval(secs => $3::double precision)
				ELSE NULL
			END
		WHERE id = $1
	`, userID, maxAttempts, lockoutDuration.Seconds())
	if err != nil {
		return fmt.Errorf("%s: update failed login: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%s: %w", op, domain.ErrUserNotFound)
	}

	return nil
}

func (p *PostgresAuthRepository) ResetFailedLogins(
	ctx context.Context,
	userID uuid.UUID,
) error {
	const op = "repository.PostgresAuthRepository.ResetFailedLogins"

	tag, err := p.pool.Exec(ctx, `
		UPDATE users
		SET failed_logins = 0, locked_until = NULL
		WHERE id = $1
			AND account_status = 'active'
			AND (locked_until IS NULL OR locked_until <= now())
	`, userID)
	if err != nil {
		return fmt.Errorf("%s: reset failed logins: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%s: %w", op, domain.ErrInvalidCredentials)
	}

	return nil
}
