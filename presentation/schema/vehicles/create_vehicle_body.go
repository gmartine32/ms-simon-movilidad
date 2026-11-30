package vehicles

import validation "github.com/go-ozzo/ozzo-validation"

type CreateVehicleBody struct {
	Plate              string  `json:"plate"`
	Brand              string  `json:"brand"`
	Model              string  `json:"model"`
	Year               int     `json:"year"`
	TankCapacityLiters float64 `json:"tank_capacity_liters"`
	AvgConsumptionLPH  float64 `json:"avg_consumption_lph"`
}

func (b CreateVehicleBody) Validate() error {
	return validation.ValidateStruct(&b,
		validation.Field(&b.Plate, validation.Required, validation.Length(3, 32)),
		validation.Field(&b.Brand, validation.Required, validation.Length(2, 100)),
		validation.Field(&b.Model, validation.Required, validation.Length(1, 100)),
		validation.Field(&b.Year, validation.Required, validation.Min(1950), validation.Max(2100)),
		validation.Field(&b.TankCapacityLiters, validation.Required, validation.Min(0.1)),
		validation.Field(&b.AvgConsumptionLPH, validation.Min(0.0)),
	)
}
