package clients

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/ports/application/use_case"
	"strings"
)

type RegisterClientEndpointServiceImpl struct {
	UpsertClientEndpointUseCase use_case.UpsertClientEndpointUseCase
}

func (s *RegisterClientEndpointServiceImpl) ExecuteService(ctx context.Context, endpoint entities.ClientEndpoint) (entities.ClientEndpoint, error) {
	endpoint.ClientID = strings.TrimSpace(endpoint.ClientID)
	endpoint.UserID = strings.TrimSpace(endpoint.UserID)
	endpoint.DeviceLabel = strings.TrimSpace(endpoint.DeviceLabel)

	if endpoint.ClientID == "" || endpoint.UserID == "" || !endpoint.ClientType.IsValid() {
		return entities.ClientEndpoint{}, domain_errors.ErrInvalidInput
	}
	return s.UpsertClientEndpointUseCase.ExecuteUseCase(ctx, endpoint)
}
