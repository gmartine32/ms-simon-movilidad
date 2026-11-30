package security

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	domain_errors "giandev/ms/domain/errors"

	"golang.org/x/crypto/argon2"
)

const (
	argon2Time    uint32 = 1
	argon2Memory  uint32 = 64 * 1024
	argon2Threads uint8  = 4
	argon2KeyLen  uint32 = 32
	argon2SaltLen int    = 16
)

type Argon2idHasherImpl struct{}

// ExecuteImpl hashes a plaintext password with Argon2id and returns a PHC-encoded string.
func (h *Argon2idHasherImpl) ExecuteImpl(plainPassword string) (string, error) {
	if plainPassword == "" {
		return "", domain_errors.ErrInvalidInput
	}

	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	hash := argon2.IDKey([]byte(plainPassword), salt, argon2Time, argon2Memory, argon2Threads, argon2KeyLen)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encoded := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argon2Memory, argon2Time, argon2Threads, b64Salt, b64Hash)
	return encoded, nil
}
