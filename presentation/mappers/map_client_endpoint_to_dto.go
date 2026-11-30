package mappers

import (
	"giandev/ms/domain/entities"
	"giandev/ms/presentation/dtos"
)

func MapClientEndpointToDto(c entities.ClientEndpoint, onlineWS bool) dtos.ClientEndpointDto {
	return dtos.ClientEndpointDto{
		ID:              c.ID,
		ClientID:        c.ClientID,
		UserID:          c.UserID,
		ClientType:      string(c.ClientType),
		DeviceLabel:     c.DeviceLabel,
		IsActive:        c.IsActive,
		IsOnlineWS:      onlineWS,
		LastConnectedAt: c.LastConnectedAt,
	}
}
