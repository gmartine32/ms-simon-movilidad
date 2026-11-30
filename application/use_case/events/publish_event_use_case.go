package events

import (
	"giandev/ms/domain/events"
	"giandev/ms/domain/ports/infrastructure"
)

type PublishEventUseCaseImpl struct {
	Repo infrastructure.EventPublisher
}

func (u *PublishEventUseCaseImpl) ExecuteUseCase(event events.DomainEvent) {
	u.Repo.ExecuteImpl(event)
}
