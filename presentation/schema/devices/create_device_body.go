package devices

import validation "github.com/go-ozzo/ozzo-validation"

type CreateDeviceBody struct {
	DeviceCode      string `json:"device_code"`
	SerialNumber    string `json:"serial_number"`
	FirmwareVersion string `json:"firmware_version"`
}

func (b CreateDeviceBody) Validate() error {
	return validation.ValidateStruct(&b,
		validation.Field(&b.DeviceCode, validation.Required, validation.Length(4, 64)),
		validation.Field(&b.SerialNumber, validation.Required, validation.Length(4, 100)),
	)
}
