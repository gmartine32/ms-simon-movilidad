package events

import (
	domain_events "giandev/ms/domain/events"
	"sync"
)

type InMemoryEventBus struct {
	mu          sync.RWMutex
	nextID      int
	subscribers map[int]func(domain_events.DomainEvent)
}

func NewInMemoryEventBus() *InMemoryEventBus {
	return &InMemoryEventBus{
		subscribers: make(map[int]func(domain_events.DomainEvent)),
	}
}
