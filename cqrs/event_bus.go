package cqrs

import (
	"context"
	"sync"

	"github.com/go-extreme/ddd-cqrs/ddd"
)

// InMemEventBus is a thread-safe in-memory implementation of EventBus.
type InMemEventBus struct {
	subscribers map[string][]EventHandler
	mu          sync.RWMutex
	logger      Logger
}

// NewInMemEventBus creates a new in-memory event bus.
func NewInMemEventBus() *InMemEventBus {
	return &InMemEventBus{
		subscribers: make(map[string][]EventHandler),
		logger:      &CQRSLogger{},
	}
}

// NewInMemEventBusWithConfig creates a new in-memory event bus with config.
func NewInMemEventBusWithConfig(config BusConfig) *InMemEventBus {
	return &InMemEventBus{
		subscribers: make(map[string][]EventHandler),
		logger:      config.Logger,
	}
}

// Subscribe registers an event handler for a specific event name.
func (b *InMemEventBus) Subscribe(eventName string, handler EventHandler) {
	if eventName == "" || handler == nil {
		return
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	b.subscribers[eventName] = append(b.subscribers[eventName], handler)
	b.logger.Debug("event handler subscribed", "event", eventName)
}

// Publish publishes one or more domain events to all registered subscribers.
func (b *InMemEventBus) Publish(ctx context.Context, events ...ddd.DomainEvent) error {
	if ctx == nil {
		ctx = context.Background()
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, event := range events {
		if event == nil {
			continue
		}

		name := event.EventName()
		b.logger.Debug("publishing event", "event", name)
		if handlers, ok := b.subscribers[name]; ok {
			for _, handler := range handlers {
				if err := handler(ctx, event); err != nil {
					b.logger.Error("event handler failed", "event", name, "error", err)
					return NewEventHandlerError(name, err.Error())
				}
			}
			b.logger.Debug("event published successfully", "event", name)
		}
	}
	return nil
}
