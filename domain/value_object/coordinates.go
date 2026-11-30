package value_object

import domain_errors "giandev/ms/domain/errors"

type Coordinates struct {
	Latitude  float64
	Longitude float64
}

func NewCoordinates(lat, lon float64) (Coordinates, error) {
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return Coordinates{}, domain_errors.ErrInvalidInput
	}
	return Coordinates{Latitude: lat, Longitude: lon}, nil
}
