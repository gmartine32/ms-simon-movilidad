package devices

import validation "github.com/go-ozzo/ozzo-validation"

type AssignDeviceBody struct {
	DeviceID          string `json:"device_id"`
	ReplacementReason string `json:"replacement_reason"`
}

func (b AssignDeviceBody) Validate() error {
	return validation.ValidateStruct(&b,
		validation.Field(&b.DeviceID, validation.Required),
	)
}
