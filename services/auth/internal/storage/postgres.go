package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (p *Postgres) CreateUser(
	ctx context.Context,
	email string,
	passwordHash string,
) (uuid.UUID, error) {
	const op = "storage.Postgres.CreateUser"

	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: begin transaction: %w", op, err)
	}
	defer tx.Rollback(context.Background())

	var userID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id
	`, email, passwordHash).Scan(&userID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "users_email_key" {
			return uuid.Nil, fmt.Errorf("%s: %w", op, domain.ErrEmailAlreadyExists)
		}

		return uuid.Nil, fmt.Errorf("%s: insert user: %w", op, err)
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id
		FROM roles
		WHERE name = 'USER'
	`, userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: assign USER role: %w", op, err)
	}
	if tag.RowsAffected() != 1 {
		return uuid.Nil, fmt.Errorf("%s: USER role is missing", op)
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, fmt.Errorf("%s: commit transaction: %w", op, err)
	}

	return userID, nil
}
