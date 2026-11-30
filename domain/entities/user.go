package entities

import (
	"giandev/ms/domain/value_object"
	"time"
)

type User struct {
	ID           string
	Email        string
	FullName     string
	PasswordHash string
	Role         value_object.Role
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type AuthClaims struct {
	Subject   string
	Email     string
	Role      value_object.Role
	Issuer    string
	IssuedAt  time.Time
	ExpiresAt time.Time
}

type AuthResult struct {
	Token     string
	ExpiresAt time.Time
	User      User
}
