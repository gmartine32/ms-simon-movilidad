package services

import (
	"giandev/ms/domain/value_object"
	"strings"
)

// MaskDeviceCode masks middle segments of a device code for non-admin users.
// Example: DEV-123456-XC54 -> DEV-****-XC54.
func MaskDeviceCode(deviceCode string, role value_object.Role) string {
	trimmed := strings.TrimSpace(deviceCode)
	if trimmed == "" || role == value_object.RoleAdmin {
		return trimmed
	}

	parts := strings.Split(trimmed, "-")
	if len(parts) >= 3 {
		return parts[0] + "-****-" + parts[len(parts)-1]
	}
	if len(parts) == 2 {
		return parts[0] + "-****"
	}
	if len(trimmed) <= 4 {
		return "****"
	}
	return "****" + trimmed[len(trimmed)-4:]
}
