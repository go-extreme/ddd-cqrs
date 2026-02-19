package events

import (
	"context"
	"fmt"
	"sync"
	"time"

	_ "github.com/go-extreme/ddd-cqrs/ddd"
	"github.com/go-extreme/ddd-cqrs/utils"
)

type IEventDispatcher interface {
	Events() []DomainEvent
	ClearEvents()
	ID() *utils.UniqueEntityID
}

type EventsManager struct {
	listeners   map[string][]EventListener
	aggregates  map[string]IEventDispatcher
	mu          sync.RWMutex
	dispatching bool
}

var (
	instance *EventsManager
	once     sync.Once
)

func GetEventsManager() *EventsManager {
	once.Do(func() {
		instance = &EventsManager{
			listeners:  make(map[string][]EventListener),
			aggregates: make(map[string]IEventDispatcher),
		}
	})
	return instance
}

func (em *EventsManager) RegisterListener(listener EventListener) {
	em.mu.Lock()
	defer em.mu.Unlock()
	eventName := listener.EventName()
	em.listeners[eventName] = append(em.listeners[eventName], listener)
}

func (em *EventsManager) UnregisterListener(listener EventListener) {
	em.mu.Lock()
	defer em.mu.Unlock()
	eventName := listener.EventName()
	listeners := em.listeners[eventName]
	for i, l := range listeners {
		if l == listener {
			em.listeners[eventName] = append(listeners[:i], listeners[i+1:]...)
			break
		}
	}
}

func (em *EventsManager) MarkAggregateForDispatch(aggregate IEventDispatcher) {
	em.mu.Lock()
	defer em.mu.Unlock()
	em.aggregates[aggregate.ID().String()] = aggregate
}

func (em *EventsManager) DispatchAggregateEvents(ctx context.Context, id *utils.UniqueEntityID) error {
	em.mu.Lock()
	aggregate, exists := em.aggregates[id.String()]
	if !exists {
		em.mu.Unlock()
		return fmt.Errorf("no aggregate found with ID: %s", id.String())
	}
	em.mu.Unlock()

	events := aggregate.Events()
	for _, event := range events {
		if err := em.dispatchEvent(ctx, event); err != nil {
			return err
		}
	}

	aggregate.ClearEvents()
	em.mu.Lock()
	delete(em.aggregates, id.String())
	em.mu.Unlock()
	return nil
}

func (em *EventsManager) dispatchEvent(ctx context.Context, event DomainEvent) error {
	em.mu.RLock()
	listeners := em.listeners[event.Name()]
	em.mu.RUnlock()

	for _, listener := range listeners {
		options := listener.Options()
		var lastErr error
		for attempt := 1; attempt <= options.MaxRetryAttempts(); attempt++ {
			if err := listener.Handle(ctx, event); err != nil {
				lastErr = err
				if attempt < options.MaxRetryAttempts() {
					time.Sleep(time.Duration(options.RetryDelayMs()*attempt) * time.Millisecond)
					continue
				}
				return fmt.Errorf("failed to handle event after %d attempts: %w", options.MaxRetryAttempts, lastErr)
			}
			return nil
		}
	}
	return nil
}

func (em *EventsManager) DispatchAllAggregatesEvents(ctx context.Context) error {
	em.mu.Lock()
	if em.dispatching {
		em.mu.Unlock()
		return fmt.Errorf("another dispatch operation is in progress")
	}
	em.dispatching = true
	aggregateIDs := make([]*utils.UniqueEntityID, 0, len(em.aggregates))
	for _, agg := range em.aggregates {
		aggregateIDs = append(aggregateIDs, agg.ID())
	}
	em.mu.Unlock()

	defer func() {
		em.mu.Lock()
		em.dispatching = false
		em.mu.Unlock()
	}()

	for _, id := range aggregateIDs {
		if err := em.DispatchAggregateEvents(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (em *EventsManager) ClearAll() {
	em.mu.Lock()
	defer em.mu.Unlock()
	em.listeners = make(map[string][]EventListener)
	em.aggregates = make(map[string]IEventDispatcher)
	em.dispatching = false
}
