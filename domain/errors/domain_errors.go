package domain_errors

import "errors"

var (
	ErrNotFound           = errors.New("resource not found")
	ErrAlreadyExists      = errors.New("resource already exists")
	ErrInvalidInput       = errors.New("invalid input")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTokenInvalid       = errors.New("token is invalid")
	ErrTokenExpired       = errors.New("token is expired")
	ErrDuplicateEvent     = errors.New("duplicate telemetry event")
	ErrInsufficientData   = errors.New("insufficient data for fuel prediction")
	ErrAlertAlreadyActive = errors.New("alert is already active")
	ErrDeviceNotAssigned  = errors.New("device is not assigned to an active vehicle")
)
