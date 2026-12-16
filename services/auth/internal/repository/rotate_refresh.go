package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (p *PostgresAuthRepository) RotateRefreshSession(
	ctx context.Context,
	oldTokenHash string,
	newTokenHash string,
	newExpiresAt time.Time,
) (domain.AuthenticatedUser, error) {
	const op = "repository.PostgresAuthRepository.RotateRefreshSession"

	if oldTokenHash == "" || newTokenHash == "" || oldTokenHash == newTokenHash {
		return domain.AuthenticatedUser{}, fmt.Errorf(
			"%s: %w", op, domain.ErrInvalidRefreshToken,
		)
	}

	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: begin transaction: %w", op, err)
	}
	defer tx.Rollback(context.Background())

	var userID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT user_id
		FROM refresh_tokens
		WHERE token_hash = $1
	`, oldTokenHash).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AuthenticatedUser{}, fmt.Errorf(
			"%s: %w", op, domain.ErrInvalidRefreshToken,
		)
	}
	if err != nil {
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: find refresh session: %w", op, err)
	}

	var accountStatus string
	err = tx.QueryRow(ctx, `
		SELECT account_status
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, userID).Scan(&accountStatus)
	if err != nil {
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: lock user: %w", op, err)
	}

	var sessionID uuid.UUID
	var expiresAt time.Time
	var revokedAt pgtype.Timestamptz
	var replacedBy pgtype.UUID
	var expired bool

	err = tx.QueryRow(ctx, `
		SELECT id, expires_at, revoked_at, replaced_by, expires_at <= now()
		FROM refresh_tokens
		WHERE token_hash = $1 AND user_id = $2
		FOR UPDATE
	`, oldTokenHash, userID).Scan(
		&sessionID,
		&expiresAt,
		&revokedAt,
		&replacedBy,
		&expired,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AuthenticatedUser{}, fmt.Errorf(
			"%s: %w", op, domain.ErrInvalidRefreshToken,
		)
	}
	if err != nil {
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: lock refresh session: %w", op, err)
	}

	if accountStatus != string(domain.AccountStatusActive) {
		_, err = tx.Exec(ctx, `
			UPDATE refresh_tokens
			SET revoked_at = now()
			WHERE user_id = $1 AND revoked_at IS NULL
		`, userID)
		if err != nil {
			return domain.AuthenticatedUser{}, fmt.Errorf("%s: revoke blocked user's sessions: %w", op, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return domain.AuthenticatedUser{}, fmt.Errorf("%s: commit blocked-user revocation: %w", op, err)
		}
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: %w", op, domain.ErrInvalidRefreshToken)
	}

	if revokedAt.Valid || replacedBy.Valid {
		_, err = tx.Exec(ctx, `
			UPDATE refresh_tokens
			SET revoked_at = now()
			WHERE user_id = $1 AND revoked_at IS NULL
		`, userID)
		if err != nil {
			return domain.AuthenticatedUser{}, fmt.Errorf("%s: revoke sessions after reuse: %w", op, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return domain.AuthenticatedUser{}, fmt.Errorf("%s: commit reuse revocation: %w", op, err)
		}
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: %w", op, domain.ErrRefreshTokenReuse)
	}

	if expired {
		_, err = tx.Exec(ctx, `
			UPDATE refresh_tokens
			SET revoked_at = now()
			WHERE id = $1 AND revoked_at IS NULL
		`, sessionID)
		if err != nil {
			return domain.AuthenticatedUser{}, fmt.Errorf("%s: revoke expired session: %w", op, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return domain.AuthenticatedUser{}, fmt.Errorf("%s: commit expired-session revocation: %w", op, err)
		}
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: %w", op, domain.ErrInvalidRefreshToken)
	}

	var roles []string
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(
			array_agg(r.name ORDER BY r.name),
			'{}'::text[]
		)
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`, userID).Scan(&roles)
	if err != nil {
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: load user roles: %w", op, err)
	}

	var nextSessionID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id
	`, userID, newTokenHash, newExpiresAt).Scan(&nextSessionID)
	if err != nil {
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: insert rotated session: %w", op, err)
	}

	tag, err := tx.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = now(), replaced_by = $2
		WHERE id = $1 AND revoked_at IS NULL AND replaced_by IS NULL
	`, sessionID, nextSessionID)
	if err != nil {
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: mark old session replaced: %w", op, err)
	}
	if tag.RowsAffected() != 1 {
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: %w", op, domain.ErrInvalidRefreshToken)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: commit rotation: %w", op, err)
	}

	return domain.AuthenticatedUser{
		ID:    userID,
		Roles: roles,
	}, nil
}
