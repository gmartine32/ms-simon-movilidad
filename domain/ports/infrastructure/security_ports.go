package infrastructure

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/events"
	"time"
)

type PasswordHasher interface {
	ExecuteImpl(plainPassword string) (string, error)
}

type PasswordVerifier interface {
	ExecuteImpl(plainPassword string, encodedHash string) (bool, error)
}

type TokenGenerator interface {
	ExecuteImpl(claims entities.AuthClaims) (string, error)
}

type TokenValidator interface {
	ExecuteImpl(tokenString string, now time.Time) (entities.AuthClaims, error)
}

type EventPublisher interface {
	ExecuteImpl(event events.DomainEvent)
}

type EventSubscriber interface {
	Subscribe(handler func(events.DomainEvent)) (unsubscribe func())
}
