package services_test

import (
	"giandev/ms/domain/services"
	"giandev/ms/domain/value_object"
	"testing"
)

func TestMaskDeviceCode_ByRoleAndFormat(t *testing.T) {
	tests := []struct {
		name string
		code string
		role value_object.Role
		want string
	}{
		{name: "admin receives unmasked code", code: "DEV-847291-XC54", role: value_object.RoleAdmin, want: "DEV-847291-XC54"},
		{name: "operator receives masked middle segment", code: "DEV-847291-XC54", role: value_object.RoleOperator, want: "DEV-****-XC54"},
		{name: "viewer receives masked middle segment", code: "DEV-593104-KM82", role: value_object.RoleViewer, want: "DEV-****-KM82"},
		{name: "two segment code masks second segment", code: "DEV-847291", role: value_object.RoleViewer, want: "DEV-****"},
		{name: "code without hyphens preserves last 4 chars", code: "TELTONIKA9204", role: value_object.RoleOperator, want: "****9204"},
		{name: "empty code remains empty", code: "", role: value_object.RoleViewer, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := services.MaskDeviceCode(tt.code, tt.role)
			if got != tt.want {
				t.Errorf("MaskDeviceCode(%q, %q) = %q, want %q", tt.code, tt.role, got, tt.want)
			}
		})
	}
}
