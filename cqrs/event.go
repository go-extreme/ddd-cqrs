package cqrs

import (
	"context"

	"github.com/go-extreme/ddd-cqrs/ddd"
)

// EventHandler handles a domain event.
// Event handlers should be idempotent as events may be replayed.
type EventHandler func(ctx context.Context, event ddd.DomainEvent) error

// EventBus publishes domain events to registered subscribers.
type EventBus interface {
	Publish(ctx context.Context, events ...ddd.DomainEvent) error
	Subscribe(eventName string, handler EventHandler)
}
