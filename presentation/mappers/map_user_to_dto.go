package mappers

import (
	"giandev/ms/domain/entities"
	"giandev/ms/presentation/dtos"
)

func MapUserToDto(user entities.User) dtos.UserDto {
	return dtos.UserDto{
		ID:       user.ID,
		Email:    user.Email,
		FullName: user.FullName,
		Role:     string(user.Role),
		IsActive: user.IsActive,
	}
}
