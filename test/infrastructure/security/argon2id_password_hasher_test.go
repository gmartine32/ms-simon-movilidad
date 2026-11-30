package security_test

import (
	"giandev/ms/infrastructure/security"
	"strings"
	"testing"
)

func TestArgon2idPasswordHasher_HashAndVerify(t *testing.T) {
	hasher := &security.Argon2idHasherImpl{}
	verifier := &security.Argon2idVerifierImpl{}

	hash, err := hasher.ExecuteImpl("SimonFleet#2026!")
	if err != nil {
		t.Fatalf("unexpected hash error: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("expected PHC argon2id prefix, got %q", hash)
	}

	matched, err := verifier.ExecuteImpl("SimonFleet#2026!", hash)
	if err != nil || !matched {
		t.Fatalf("expected password verification to succeed, got matched=%v err=%v", matched, err)
	}

	matched, err = verifier.ExecuteImpl("WrongPassword99!", hash)
	if err != nil || matched {
		t.Fatalf("expected wrong password to fail verification, got matched=%v err=%v", matched, err)
	}
}
