package service

import (
	"context"
	"fmt"
)

func (s *Auth) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error) {
	const op = "service.Auth.Login"

	user, err := s.Authenticate(ctx, email, password)
	if err != nil {
		return "", fmt.Errorf("%s: authenticate: %w", op, err)
	}

	token, err := s.tokenSigner.SignAccessToken(user)
	if err != nil {
		return "", fmt.Errorf("%s: sign access token: %w", op, err)
	}

	return token, nil
}
