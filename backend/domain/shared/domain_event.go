package shared

import "time"

type DomainEvent interface {
	OccurredAt() time.Time
	EventType() string
}

type DomainEventPublisher interface {
	Publish(event DomainEvent) error
}

type BaseDomainEvent struct {
	occurredAt time.Time
	eventType  string
}

func NewBaseDomainEvent(eventType string) BaseDomainEvent {
	return BaseDomainEvent{
		occurredAt: time.Now(),
		eventType:  eventType,
	}
}

func (e BaseDomainEvent) OccurredAt() time.Time {
	return e.occurredAt
}

func (e BaseDomainEvent) EventType() string {
	return e.eventType
}
