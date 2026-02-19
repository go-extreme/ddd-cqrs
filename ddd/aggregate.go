package ddd

import (
	"log"
)

// AggregateConfig holds configuration for aggregate creation.
type AggregateConfig struct {
	IDGenerator IDGeneratorType
}

var defaultConfig = AggregateConfig{
	IDGenerator: IDGeneratorUUIDv7,
}

// SetDefaultAggregateConfig sets the default configuration for aggregate creation.
func SetDefaultAggregateConfig(config AggregateConfig) {
	defaultConfig = config
}

// Aggregate represents an aggregate root that manages domain events.
// Aggregates are consistency boundaries in DDD.
type Aggregate interface {
	Entity
	Events() []DomainEvent
	ClearEvents()
	AddEvent(DomainEvent)
}

// BaseAggregate provides a default implementation for Aggregate.
// Embed this in your domain aggregates to handle event management.
type BaseAggregate struct {
	id     string
	events []DomainEvent
}

// NewBaseAggregate creates a new aggregate with auto-generated ID based on config.
// Uses default config if not provided.
func NewBaseAggregate(config ...AggregateConfig) BaseAggregate {
	var id string
	cfg := defaultConfig
	if len(config) > 0 {
		cfg = config[0]
	}

	switch cfg.IDGenerator {
	case IDGeneratorSnowflake:
		id = generateSnowflakeID()
	default:
		id = generateUUIDv7()
	}

	return BaseAggregate{
		id:     id,
		events: make([]DomainEvent, 0),
	}
}

// NewBaseAggregateWithID creates a new aggregate with a custom ID.
// If id is empty, generates ID using configured generator (default: UUIDv7).
func NewBaseAggregateWithID(id string, config ...AggregateConfig) BaseAggregate {
	if id == "" {
		return NewBaseAggregate(config...)
	}

	return BaseAggregate{
		id:     id,
		events: make([]DomainEvent, 0),
	}
}

// ID returns the unique identifier of the aggregate.
func (a *BaseAggregate) ID() string {
	return a.id
}

// Events returns a copy of all uncommitted domain events.
func (a *BaseAggregate) Events() []DomainEvent {
	if a.events == nil {
		return []DomainEvent{}
	}
	eventsCopy := make([]DomainEvent, len(a.events))
	copy(eventsCopy, a.events)
	return eventsCopy
}

// ClearEvents removes all uncommitted events.
// Call this after successfully persisting events.
func (a *BaseAggregate) ClearEvents() {
	a.events = make([]DomainEvent, 0)
}

// AddEvent adds a new domain event to the aggregate.
func (a *BaseAggregate) AddEvent(event DomainEvent) {
	if event == nil {
		log.Fatal("cannot add nil event")
		return
	}
	a.events = append(a.events, event)
}
