package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
)

type JWTGeneratorHS256Impl struct {
	Secret []byte
}

// ExecuteImpl manually constructs and signs a JWT using HMAC-SHA256 and Base64URL encoding.
func (g *JWTGeneratorHS256Impl) ExecuteImpl(claims entities.AuthClaims) (string, error) {
	if len(g.Secret) == 0 || claims.Subject == "" || !claims.Role.IsValid() {
		return "", domain_errors.ErrInvalidInput
	}

	headerJSON, err := json.Marshal(struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
	}{
		Alg: "HS256",
		Typ: "JWT",
	})
	if err != nil {
		return "", fmt.Errorf("marshal jwt header: %w", err)
	}

	payloadJSON, err := json.Marshal(struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
		Role  string `json:"role"`
		Iss   string `json:"iss,omitempty"`
		Iat   int64  `json:"iat"`
		Exp   int64  `json:"exp"`
	}{
		Sub:   claims.Subject,
		Email: claims.Email,
		Role:  string(claims.Role),
		Iss:   claims.Issuer,
		Iat:   claims.IssuedAt.UTC().Unix(),
		Exp:   claims.ExpiresAt.UTC().Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("marshal jwt payload: %w", err)
	}

	encodedHeader := base64.RawURLEncoding.EncodeToString(headerJSON)
	encodedPayload := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := encodedHeader + "." + encodedPayload

	mac := hmac.New(sha256.New, g.Secret)
	_, _ = mac.Write([]byte(signingInput))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return signingInput + "." + signature, nil
}
