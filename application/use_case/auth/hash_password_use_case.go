package auth

import "giandev/ms/domain/ports/infrastructure"

type HashPasswordUseCaseImpl struct {
	Repo infrastructure.PasswordHasher
}

func (u *HashPasswordUseCaseImpl) ExecuteUseCase(plainPassword string) (string, error) {
	return u.Repo.ExecuteImpl(plainPassword)
}
