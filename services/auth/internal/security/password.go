package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonMemory      uint32 = 19 * 1024 // KiB, 19 MiB
	argonIterations  uint32 = 2
	argonParallelism uint8  = 1
	saltLength              = 16
	keyLength               = 32
)

func HashPassword(password string) (string, error) {
	const op = "security.HashPassword"

	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("%s: generate salt: %w", op, err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argonIterations,
		argonMemory,
		argonParallelism,
		keyLength,
	)

	return fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory,
		argonIterations,
		argonParallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

func VerifyPassword(password, encodedHash string) (bool, error) {
	const op = "security.VerifyPassword"

	if len(encodedHash) > 256 {
		return false, fmt.Errorf("%s: password hash is too long", op)
	}

	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false, fmt.Errorf("%s: invalid password hash format", op)
	}

	params := make(map[string]uint32, 3)
	for _, param := range strings.Split(parts[3], ",") {
		keyValue := strings.SplitN(param, "=", 2)
		if len(keyValue) != 2 {
			return false, fmt.Errorf("%s: invalid Argon2 parameter", op)
		}
		if _, exists := params[keyValue[0]]; exists {
			return false, fmt.Errorf("%s: duplicate Argon2 parameter", op)
		}

		value, err := strconv.ParseUint(keyValue[1], 10, 32)
		if err != nil {
			return false, fmt.Errorf("%s: parse Argon2 parameter: %w", op, err)
		}
		params[keyValue[0]] = uint32(value)
	}

	if len(params) != 3 ||
		params["m"] != argonMemory ||
		params["t"] != argonIterations ||
		params["p"] != uint32(argonParallelism) {
		return false, fmt.Errorf("%s: unsupported Argon2 parameters", op)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("%s: decode salt: %w", op, err)
	}
	if len(salt) != saltLength {
		return false, fmt.Errorf("%s: invalid salt length", op)
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("%s: decode password hash: %w", op, err)
	}
	if len(expectedHash) != keyLength {
		return false, fmt.Errorf("%s: invalid password hash length", op)
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		argonIterations,
		argonMemory,
		argonParallelism,
		keyLength,
	)

	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
