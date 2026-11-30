package mappers

import (
	"errors"
	domain_errors "giandev/ms/domain/errors"
	"net/http"
)

func MapDomainErrorToHTTP(err error) (int, string) {
	switch {
	case errors.Is(err, domain_errors.ErrInvalidInput):
		return http.StatusBadRequest, "invalid input"
	case errors.Is(err, domain_errors.ErrInvalidCredentials), errors.Is(err, domain_errors.ErrUnauthorized),
		errors.Is(err, domain_errors.ErrTokenInvalid), errors.Is(err, domain_errors.ErrTokenExpired):
		return http.StatusUnauthorized, err.Error()
	case errors.Is(err, domain_errors.ErrForbidden):
		return http.StatusForbidden, "access denied"
	case errors.Is(err, domain_errors.ErrNotFound):
		return http.StatusNotFound, "resource not found"
	case errors.Is(err, domain_errors.ErrAlreadyExists), errors.Is(err, domain_errors.ErrAlertAlreadyActive):
		return http.StatusConflict, err.Error()
	case errors.Is(err, domain_errors.ErrDeviceNotAssigned):
		return http.StatusUnprocessableEntity, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
