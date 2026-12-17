package security

import (
	"encoding/base64"
	"math/big"
)

type JSONWebKey struct {
	KeyType   string `json:"kty"`
	Use       string `json:"use"`
	Algorithm string `json:"alg"`
	KeyID     string `json:"kid"`
	Modulus   string `json:"n"`
	Exponent  string `json:"e"`
}

type JSONWebKeySet struct {
	Keys []JSONWebKey `json:"keys"`
}

func (s *AccessTokenSigner) PublicJWKS() JSONWebKeySet {
	publicKey := &s.privateKey.PublicKey

	return JSONWebKeySet{
		Keys: []JSONWebKey{
			{
				KeyType:   "RSA",
				Use:       "sig",
				Algorithm: "RS256",
				KeyID:     s.keyID,
				Modulus:   base64.RawURLEncoding.EncodeToString(publicKey.N.Bytes()),
				Exponent:  base64.RawURLEncoding.EncodeToString(big.NewInt(int64(publicKey.E)).Bytes()),
			},
		},
	}
}
