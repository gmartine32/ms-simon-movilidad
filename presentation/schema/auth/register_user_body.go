package auth

import (
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
)

type RegisterUserBody struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (b RegisterUserBody) Validate() error {
	return validation.ValidateStruct(&b,
		validation.Field(&b.Email, validation.Required, is.Email),
		validation.Field(&b.FullName, validation.Required, validation.Length(2, 150)),
		validation.Field(&b.Password, validation.Required, validation.Length(8, 128)),
		validation.Field(&b.Role, validation.Required, validation.In("ADMIN", "OPERATOR", "VIEWER")),
	)
}
