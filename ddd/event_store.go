package ddd

import "context"

// EventStore persists and retrieves domain events for event sourcing.
type EventStore interface {
	// SaveEvents appends events to an aggregate's event stream.
	SaveEvents(ctx context.Context, aggregateID string, events []DomainEvent, expectedVersion int) error
	// LoadEvents retrieves all events for an aggregate.
	LoadEvents(ctx context.Context, aggregateID string) ([]DomainEvent, error)
	// LoadEventsAfterVersion retrieves events after a specific version.
	LoadEventsAfterVersion(ctx context.Context, aggregateID string, version int) ([]DomainEvent, error)
}

// EventSourcedAggregate represents an aggregate that can be reconstituted from events.
type EventSourcedAggregate interface {
	Aggregate
	// ApplyEvent applies an event to rebuild aggregate state.
	ApplyEvent(event DomainEvent)
	// Version returns the current version of the aggregate.
	Version() int
	// IncrementVersion increments the aggregate version.
	IncrementVersion()
}

// BaseEventSourcedAggregate provides event sourcing capabilities.
type BaseEventSourcedAggregate struct {
	BaseAggregate
	version int
}

// NewBaseEventSourcedAggregate creates a new event-sourced aggregate.
func NewBaseEventSourcedAggregate(config ...AggregateConfig) BaseEventSourcedAggregate {
	return BaseEventSourcedAggregate{
		BaseAggregate: NewBaseAggregate(config...),
		version:       0,
	}
}

// NewBaseEventSourcedAggregateWithID creates a new event-sourced aggregate with ID.
func NewBaseEventSourcedAggregateWithID(id string, config ...AggregateConfig) BaseEventSourcedAggregate {
	return BaseEventSourcedAggregate{
		BaseAggregate: NewBaseAggregateWithID(id, config...),
		version:       0,
	}
}

// Version returns the current version.
func (a *BaseEventSourcedAggregate) Version() int {
	return a.version
}

// IncrementVersion increments the version.
func (a *BaseEventSourcedAggregate) IncrementVersion() {
	a.version++
}

// LoadFromHistory reconstitutes aggregate from events.
func (a *BaseEventSourcedAggregate) LoadFromHistory(events []DomainEvent, applyFunc func(DomainEvent)) {
	for _, event := range events {
		applyFunc(event)
		a.version++
	}
	a.ClearEvents()
}
