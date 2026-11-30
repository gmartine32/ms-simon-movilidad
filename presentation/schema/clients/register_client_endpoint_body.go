package clients

import validation "github.com/go-ozzo/ozzo-validation"

type RegisterClientEndpointBody struct {
	ClientID    string   `json:"client_id"`
	ClientType  string   `json:"client_type"`
	DeviceLabel string   `json:"device_label"`
	VehicleIDs  []string `json:"vehicle_ids"`
	DeviceIDs   []string `json:"device_ids"`
}

func (b RegisterClientEndpointBody) Validate() error {
	return validation.ValidateStruct(&b,
		validation.Field(&b.ClientID, validation.Required, validation.Length(2, 128)),
		validation.Field(&b.ClientType, validation.Required, validation.In("WEB", "MOBILE", "DESKTOP", "IOT_DEVICE")),
	)
}
