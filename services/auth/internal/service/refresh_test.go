package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/Forestvov/platform-go/services/auth/internal/security"
	"github.com/google/uuid"
)

func TestRefresh_EmptyToken(t *testing.T) {
	auth := NewAuth(nil, nil, time.Hour)

	_, err := auth.Refresh(context.Background(), "")
	if !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("Refresh() error = %v, want %v", err, domain.ErrInvalidRefreshToken)
	}
}

type refreshRepositoryStub struct {
	AuthRepository

	user         domain.AuthenticatedUser
	oldTokenHash string
	newTokenHash string
	expiresAt    time.Time

	err error
}

func (r *refreshRepositoryStub) RotateRefreshSession(
	_ context.Context,
	oldTokenHash string,
	newTokenHash string,
	expiresAt time.Time,
) (domain.AuthenticatedUser, error) {
	r.oldTokenHash = oldTokenHash
	r.newTokenHash = newTokenHash
	r.expiresAt = expiresAt

	return r.user, r.err
}

type refreshSignerStub struct {
	user   domain.AuthenticatedUser
	called bool
	err    error
}

func (s *refreshSignerStub) SignAccessToken(
	user domain.AuthenticatedUser,
) (string, error) {
	s.called = true
	s.user = user
	if s.err != nil {
		return "", s.err
	}
	return "signed-access-token", nil
}

func TestRefresh_Success(t *testing.T) {
	user := domain.AuthenticatedUser{ID: uuid.New(), Roles: []string{"USER"}}
	repo := &refreshRepositoryStub{user: user}
	signer := &refreshSignerStub{}
	auth := NewAuth(repo, signer, time.Hour)

	rawRefreshToken := "old-refresh-token"
	tokens, err := auth.Refresh(context.Background(), rawRefreshToken)
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}

	if tokens.AccessToken != "signed-access-token" {
		t.Errorf("AccessToken = %q, want %q", tokens.AccessToken, "signed-access-token")
	}
	if tokens.RefreshToken == "" || tokens.RefreshToken == rawRefreshToken {
		t.Fatal("Refresh() did not return a new refresh token")
	}

	if got, want := repo.oldTokenHash, security.HashRefreshToken(rawRefreshToken); got != want {
		t.Errorf("old token hash = %q, want %q", got, want)
	}
	if got, want := repo.newTokenHash, security.HashRefreshToken(tokens.RefreshToken); got != want {
		t.Errorf("new token hash = %q, want %q", got, want)
	}
	if signer.user.ID != user.ID {
		t.Errorf("signer received user ID %s, want %s", signer.user.ID, user.ID)
	}
}

func TestRefresh_RepositoryError(t *testing.T) {
	repo := &refreshRepositoryStub{err: domain.ErrRefreshTokenReuse}
	signer := &refreshSignerStub{}
	auth := NewAuth(repo, signer, time.Hour)

	_, err := auth.Refresh(context.Background(), "reused-refresh-token")
	if !errors.Is(err, domain.ErrRefreshTokenReuse) {
		t.Fatalf("Refresh() error = %v, want %v", err, domain.ErrRefreshTokenReuse)
	}
	if signer.called {
		t.Fatal("signer was called after repository rejected the refresh token")
	}
}

func TestRefresh_SignerError(t *testing.T) {
	signErr := errors.New("signing failed")
	repo := &refreshRepositoryStub{
		user: domain.AuthenticatedUser{ID: uuid.New()},
	}
	signer := &refreshSignerStub{err: signErr}
	auth := NewAuth(repo, signer, time.Hour)

	_, err := auth.Refresh(context.Background(), "valid-refresh-token")
	if !errors.Is(err, signErr) {
		t.Fatalf("Refresh() error = %v, want %v", err, signErr)
	}
	if !signer.called {
		t.Fatal("signer was not called")
	}
}
