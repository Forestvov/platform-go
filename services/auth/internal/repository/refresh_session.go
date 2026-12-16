package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func (p *PostgresAuthRepository) CreateRefreshSession(
	ctx context.Context,
	userID uuid.UUID,
	tokenHash string,
	expiresAt time.Time,
) (uuid.UUID, error) {
	const op = "repository.PostgresAuthRepository.CreateRefreshSession"

	var sessionID uuid.UUID
	err := p.pool.QueryRow(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id
	`, userID, tokenHash, expiresAt).Scan(&sessionID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: insert refresh session: %w", op, err)
	}

	return sessionID, nil
}
