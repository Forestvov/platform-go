package repository

import (
	"context"
	"fmt"
)

func (p *PostgresAuthRepository) RevokeRefreshSession(
	ctx context.Context,
	tokenHash string,
) error {
	const op = "repository.PostgresAuthRepository.RevokeRefreshSession"

	_, err := p.pool.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = now()
		WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash)
	if err != nil {
		return fmt.Errorf("%s: revoke refresh session: %w", op, err)
	}

	return nil
}
