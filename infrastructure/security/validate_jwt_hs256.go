package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/value_object"
	"strings"
	"time"
)

type JWTValidatorHS256Impl struct {
	Secret []byte
}

// ExecuteImpl manually parses and validates an HS256 JWT with constant-time signature comparison.
func (v *JWTValidatorHS256Impl) ExecuteImpl(tokenString string, now time.Time) (entities.AuthClaims, error) {
	if len(v.Secret) == 0 || strings.TrimSpace(tokenString) == "" {
		return entities.AuthClaims{}, domain_errors.ErrTokenInvalid
	}

	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return entities.AuthClaims{}, domain_errors.ErrTokenInvalid
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return entities.AuthClaims{}, domain_errors.ErrTokenInvalid
	}
	var header struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return entities.AuthClaims{}, domain_errors.ErrTokenInvalid
	}
	if header.Alg != "HS256" || (header.Typ != "" && header.Typ != "JWT") {
		return entities.AuthClaims{}, domain_errors.ErrTokenInvalid
	}

	providedSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return entities.AuthClaims{}, domain_errors.ErrTokenInvalid
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, v.Secret)
	_, _ = mac.Write([]byte(signingInput))
	expectedSig := mac.Sum(nil)
	if subtle.ConstantTimeCompare(providedSig, expectedSig) != 1 {
		return entities.AuthClaims{}, domain_errors.ErrTokenInvalid
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return entities.AuthClaims{}, domain_errors.ErrTokenInvalid
	}
	var payload struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
		Role  string `json:"role"`
		Iss   string `json:"iss"`
		Iat   int64  `json:"iat"`
		Exp   int64  `json:"exp"`
	}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return entities.AuthClaims{}, domain_errors.ErrTokenInvalid
	}

	role := value_object.Role(payload.Role)
	if payload.Sub == "" || !role.IsValid() || payload.Exp == 0 {
		return entities.AuthClaims{}, domain_errors.ErrTokenInvalid
	}

	expiresAt := time.Unix(payload.Exp, 0).UTC()
	if !now.UTC().Before(expiresAt) {
		return entities.AuthClaims{}, domain_errors.ErrTokenExpired
	}

	return entities.AuthClaims{
		Subject:   payload.Sub,
		Email:     payload.Email,
		Role:      role,
		Issuer:    payload.Iss,
		IssuedAt:  time.Unix(payload.Iat, 0).UTC(),
		ExpiresAt: expiresAt,
	}, nil
}
