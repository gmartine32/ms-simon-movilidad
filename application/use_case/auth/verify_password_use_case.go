package auth

import "giandev/ms/domain/ports/infrastructure"

type VerifyPasswordUseCaseImpl struct {
	Repo infrastructure.PasswordVerifier
}

func (u *VerifyPasswordUseCaseImpl) ExecuteUseCase(plainPassword, encodedHash string) (bool, error) {
	return u.Repo.ExecuteImpl(plainPassword, encodedHash)
}
