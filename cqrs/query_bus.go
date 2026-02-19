package cqrs

import (
	"context"
	"reflect"
	"sync"
)

// InMemQueryBus is a thread-safe in-memory implementation of QueryBus.
type InMemQueryBus struct {
	handlers map[reflect.Type]any
	mu       sync.RWMutex
	logger   Logger
}

// NewInMemQueryBus creates a new in-memory query bus.
func NewInMemQueryBus() *InMemQueryBus {
	return &InMemQueryBus{
		handlers: make(map[reflect.Type]any),
		logger:   &CQRSLogger{},
	}
}

// NewInMemQueryBusWithConfig creates a new in-memory query bus with config.
func NewInMemQueryBusWithConfig(config BusConfig) *InMemQueryBus {
	return &InMemQueryBus{
		handlers: make(map[reflect.Type]any),
		logger:   config.Logger,
	}
}

// Register registers a query handler for a specific query type.
func (b *InMemQueryBus) Register(query Query, handler any) error {
	if query == nil {
		return NewQueryHandlerError("", ErrMsgQueryNil)
	}
	if handler == nil {
		return NewQueryHandlerError("", ErrMsgHandlerNil)
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	t := reflect.TypeOf(query)
	if _, exists := b.handlers[t]; exists {
		b.logger.Error("query handler already registered", "type", t.String())
		return NewQueryHandlerError(t.String(), ErrMsgHandlerRegistered)
	}

	handleMethod := reflect.ValueOf(handler).MethodByName("Handle")
	if !handleMethod.IsValid() {
		b.logger.Error("handler missing Handle method", "type", t.String())
		return NewQueryHandlerError(t.String(), ErrMsgNoHandleMethod)
	}

	b.handlers[t] = handler
	b.logger.Debug("query handler registered", "type", t.String())
	return nil
}

// Ask dispatches a query to its registered handler and returns the result.
func (b *InMemQueryBus) Ask(ctx context.Context, query Query) (any, error) {
	if query == nil {
		return nil, NewQueryHandlerError("", ErrMsgQueryNil)
	}
	if ctx == nil {
		ctx = context.Background()
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	b.mu.RLock()
	t := reflect.TypeOf(query)
	handler, ok := b.handlers[t]
	b.mu.RUnlock()

	if !ok {
		b.logger.Error("no handler registered for query", "type", t.String())
		return nil, NewQueryHandlerError(t.String(), ErrMsgNoHandler)
	}

	b.logger.Debug("executing query", "type", t.String())

	handleMethod := reflect.ValueOf(handler).MethodByName("Handle")
	if !handleMethod.IsValid() {
		return nil, NewQueryHandlerError(t.String(), ErrMsgNoHandleMethod)
	}

	results := handleMethod.Call([]reflect.Value{
		reflect.ValueOf(ctx),
		reflect.ValueOf(query),
	})

	var res any
	if len(results) > 0 {
		res = results[0].Interface()
	}

	var err error
	if len(results) > 1 && !results[1].IsNil() {
		err = results[1].Interface().(error)
		b.logger.Error("query execution failed", "type", t.String(), "error", err)
	} else {
		b.logger.Debug("query executed successfully", "type", t.String())
	}

	return res, err
}
