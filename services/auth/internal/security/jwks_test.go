package security

import (
	"bytes"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"testing"
)

func TestAccessTokenSigner_PublicJWKS(t *testing.T) {
	modulus := big.NewInt(3233)
	exponent := 17

	signer := &AccessTokenSigner{
		privateKey: &rsa.PrivateKey{
			PublicKey: rsa.PublicKey{
				N: modulus,
				E: exponent,
			},
		},
		keyID: "test-key-id",
	}

	got := signer.PublicJWKS()
	if len(got.Keys) != 1 {
		t.Fatalf("JWKS keys count = %d, want 1", len(got.Keys))
	}

	want := JSONWebKey{
		KeyType:   "RSA",
		Use:       "sig",
		Algorithm: "RS256",
		KeyID:     "test-key-id",
		Modulus:   base64.RawURLEncoding.EncodeToString(modulus.Bytes()),
		Exponent:  base64.RawURLEncoding.EncodeToString(big.NewInt(int64(exponent)).Bytes()),
	}
	if got.Keys[0] != want {
		t.Fatalf("JWKS key = %+v, want %+v", got.Keys[0], want)
	}

	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal JWKS: %v", err)
	}

	wantJSON, err := json.Marshal(JSONWebKeySet{Keys: []JSONWebKey{want}})
	if err != nil {
		t.Fatalf("marshal expected JWKS: %v", err)
	}

	if !bytes.Equal(gotJSON, wantJSON) {
		t.Errorf("JWKS JSON = %s, want %s", gotJSON, wantJSON)
	}
}
