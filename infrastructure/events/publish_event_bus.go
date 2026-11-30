package events

import domain_events "giandev/ms/domain/events"

func (b *InMemoryEventBus) ExecuteImpl(event domain_events.DomainEvent) {
	b.mu.RLock()
	handlers := make([]func(domain_events.DomainEvent), 0, len(b.subscribers))
	for _, fn := range b.subscribers {
		handlers = append(handlers, fn)
	}
	b.mu.RUnlock()

	for _, fn := range handlers {
		fn(event)
	}
}
