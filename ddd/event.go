package ddd

import "time"

// DomainEvent represents a significant state change in the domain.
// Events are immutable facts that have occurred in the system.
type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
	Metadata() map[string]any
	EventId() string
}

// BaseEvent provides a default implementation for DomainEvent.
// Embed this in your custom events to automatically handle timestamp and metadata.
type BaseEvent struct {
	eventId        string
	occurredAtTime time.Time
	metaData       map[string]any
}

// OccurredAt returns when the event occurred.
func (e BaseEvent) OccurredAt() time.Time {
	return e.occurredAtTime
}

func (e BaseEvent) EventId() string {
	return e.eventId
}

// Metadata returns the event metadata.
func (e BaseEvent) Metadata() map[string]any {
	return e.metaData
}

// NewBaseEvent creates a new BaseEvent with the current UTC time.
func NewBaseEvent() BaseEvent {
	return BaseEvent{
		eventId:        generateUUIDv7(),
		occurredAtTime: time.Now().UTC(),
		metaData:       make(map[string]any),
	}
}

// NewBaseEventWithMetadata creates a new BaseEvent with the current UTC time and metadata.
func NewBaseEventWithMetadata(metadata map[string]any) BaseEvent {
	return BaseEvent{
		eventId:        generateUUIDv7(),
		occurredAtTime: time.Now().UTC(),
		metaData:       metadata,
	}
}
