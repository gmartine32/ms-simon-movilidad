package notifications

import validation "github.com/go-ozzo/ozzo-validation"

type SendNotificationBody struct {
	Title             string   `json:"title"`
	Message           string   `json:"message"`
	Severity          string   `json:"severity"`
	VehicleID         string   `json:"vehicle_id"`
	DeviceCode        string   `json:"device_code"`
	TargetClientIDs   []string `json:"target_client_ids"`
	TargetUserIDs     []string `json:"target_user_ids"`
	TargetClientTypes []string `json:"target_client_types"`
}

func (b SendNotificationBody) Validate() error {
	return validation.ValidateStruct(&b,
		validation.Field(&b.Title, validation.Required, validation.Length(1, 150)),
		validation.Field(&b.Message, validation.Required, validation.Length(1, 1000)),
		validation.Field(&b.Severity, validation.In("", "WARNING", "CRITICAL")),
	)
}
