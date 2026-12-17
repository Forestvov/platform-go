package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Forestvov/platform-go/services/auth/internal/security"
)

type logoutRepositoryStub struct {
	AuthRepository

	revokedTokenHash string
	err              error
}

func (r *logoutRepositoryStub) RevokeRefreshSession(
	_ context.Context,
	tokenHash string,
) error {
	r.revokedTokenHash = tokenHash
	return r.err
}

func TestLogout_Success(t *testing.T) {
	repo := &logoutRepositoryStub{}
	auth := NewAuth(repo, nil, time.Hour)
	rawRefreshToken := "refresh-token-value"

	if err := auth.Logout(context.Background(), rawRefreshToken); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}

	wantHash := security.HashRefreshToken(rawRefreshToken)
	if repo.revokedTokenHash != wantHash {
		t.Errorf("revoked token hash = %q, want %q", repo.revokedTokenHash, wantHash)
	}
}

func TestLogout_RepositoryError(t *testing.T) {
	repoErr := errors.New("database unavailable")
	repo := &logoutRepositoryStub{err: repoErr}
	auth := NewAuth(repo, nil, time.Hour)

	err := auth.Logout(context.Background(), "refresh-token-value")
	if !errors.Is(err, repoErr) {
		t.Fatalf("Logout() error = %v, want %v", err, repoErr)
	}
}
