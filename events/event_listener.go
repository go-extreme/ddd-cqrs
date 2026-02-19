package events

import "context"

type EventHandlerOptions struct {
	async            bool
	priority         int
	maxRetryAttempts int
	retryDelayMs     int
}

func (e *EventHandlerOptions) SetAsync(async bool) {
	e.async = async
}

func (e *EventHandlerOptions) SetPriority(priority int) {
	e.priority = priority
}

func (e *EventHandlerOptions) SetMaxRetryAttempts(maxRetryAttempts int) {
	e.maxRetryAttempts = maxRetryAttempts
}

func (e *EventHandlerOptions) SetRetryDelayMs(retryDelayMs int) {
	e.retryDelayMs = retryDelayMs
}

func (e EventHandlerOptions) RetryDelayMs() int {
	return e.retryDelayMs
}

func (e EventHandlerOptions) MaxRetryAttempts() int {
	return e.maxRetryAttempts
}

func (e EventHandlerOptions) Priority() int {
	return e.priority
}

func (e EventHandlerOptions) Async() bool {
	return e.async
}

type EventListener interface {
	EventName() string
	Handle(ctx context.Context, event DomainEvent) error
	Options() EventHandlerOptions
}

type BaseEventListener struct {
	eventName string
	options   EventHandlerOptions
}

func NewBaseEventListener(eventName string, options *EventHandlerOptions) *BaseEventListener {
	if options == nil {
		options = &EventHandlerOptions{
			async:            true,
			priority:         0,
			maxRetryAttempts: 3,
			retryDelayMs:     1000,
		}
	}
	return &BaseEventListener{eventName: eventName, options: *options}
}

func (l *BaseEventListener) EventName() string {
	return l.eventName
}

func (l *BaseEventListener) Options() EventHandlerOptions {
	return l.options
}

func (l *BaseEventListener) Unregister(listener EventListener) {
	GetEventsManager().UnregisterListener(listener)
}
