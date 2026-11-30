package events

import domain_events "giandev/ms/domain/events"

func (b *InMemoryEventBus) Subscribe(handler func(domain_events.DomainEvent)) func() {
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.subscribers[id] = handler
	b.mu.Unlock()

	return func() {
		b.mu.Lock()
		delete(b.subscribers, id)
		b.mu.Unlock()
	}
}
