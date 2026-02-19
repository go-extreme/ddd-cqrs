package cqrs

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

// InMemCommandBus is a thread-safe in-memory implementation of CommandBus.
type InMemCommandBus struct {
	handlers map[reflect.Type]any
	mu       sync.RWMutex
	logger   Logger
}

// NewInMemCommandBus creates a new in-memory command bus.
func NewInMemCommandBus() *InMemCommandBus {
	return &InMemCommandBus{
		handlers: make(map[reflect.Type]any),
		logger:   &CQRSLogger{},
	}
}

// NewInMemCommandBusWithConfig creates a new in-memory command bus with config.
func NewInMemCommandBusWithConfig(config BusConfig) *InMemCommandBus {
	return &InMemCommandBus{
		handlers: make(map[reflect.Type]any),
		logger:   config.Logger,
	}
}

// Register registers a command handler for a specific command type.
func (b *InMemCommandBus) Register(cmd Command, handler any) error {
	if cmd == nil {
		return NewCommandHandlerError("", ErrMsgCommandNil)
	}
	if handler == nil {
		return NewCommandHandlerError("", ErrMsgHandlerNil)
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	t := reflect.TypeOf(cmd)
	if _, exists := b.handlers[t]; exists {
		b.logger.Error("command handler already registered", "type", t.String())
		return NewCommandHandlerError(t.String(), ErrMsgHandlerRegistered)
	}

	handleMethod := reflect.ValueOf(handler).MethodByName("Handle")
	if !handleMethod.IsValid() {
		b.logger.Error("handler missing Handle method", "type", t.String())
		return NewCommandHandlerError(t.String(), ErrMsgNoHandleMethod)
	}

	b.handlers[t] = handler
	b.logger.Debug("command handler registered", "type", t.String())
	return nil
}

// Dispatch dispatches a command without returning a result.
func (b *InMemCommandBus) Dispatch(ctx context.Context, cmd Command) error {
	if cmd == nil {
		return NewCommandHandlerError("", ErrMsgCommandNil)
	}
	if ctx == nil {
		ctx = context.Background()
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	b.mu.RLock()
	t := reflect.TypeOf(cmd)
	handler, ok := b.handlers[t]
	b.mu.RUnlock()

	if !ok {
		b.logger.Error("no handler registered for command", "type", t.String())
		return NewCommandHandlerError(t.String(), ErrMsgNoHandler)
	}

	b.logger.Debug("dispatching command", "type", t.String())

	handleMethod := reflect.ValueOf(handler).MethodByName("Handle")
	if !handleMethod.IsValid() {
		return NewCommandHandlerError(t.String(), ErrMsgNoHandleMethod)
	}

	results := handleMethod.Call([]reflect.Value{
		reflect.ValueOf(ctx),
		reflect.ValueOf(cmd),
	})

	if len(results) == 2 {
		if !results[1].IsNil() {
			err := results[1].Interface().(error)
			b.logger.Error("command execution failed", "type", t.String(), "error", err)
			return err
		}
		b.logger.Debug("command executed successfully", "type", t.String())
		return nil
	}

	if len(results) == 1 && !results[0].IsNil() {
		err := results[0].Interface().(error)
		b.logger.Error("command execution failed", "type", t.String(), "error", err)
		return err
	}

	b.logger.Debug("command executed successfully", "type", t.String())
	return nil
}

// Handle dispatches a command and returns the result as string.
func (b *InMemCommandBus) Handle(ctx context.Context, cmd Command) (string, error) {
	if cmd == nil {
		return "", NewCommandHandlerError("", ErrMsgCommandNil)
	}
	if ctx == nil {
		ctx = context.Background()
	}

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}

	b.mu.RLock()
	t := reflect.TypeOf(cmd)
	handler, ok := b.handlers[t]
	b.mu.RUnlock()

	if !ok {
		b.logger.Error("no handler registered for command", "type", t.String())
		return "", NewCommandHandlerError(t.String(), ErrMsgNoHandler)
	}

	b.logger.Debug("handling command", "type", t.String())

	handleMethod := reflect.ValueOf(handler).MethodByName("Handle")
	if !handleMethod.IsValid() {
		return "", NewCommandHandlerError(t.String(), ErrMsgNoHandleMethod)
	}

	results := handleMethod.Call([]reflect.Value{
		reflect.ValueOf(ctx),
		reflect.ValueOf(cmd),
	})

	if len(results) == 2 {
		var res string
		if !results[0].IsZero() && results[0].CanInterface() {
			val := results[0].Interface()
			switch v := val.(type) {
			case string:
				res = v
			default:
				return extractID(val)
			}
		}

		var err error
		if !results[1].IsNil() {
			err = results[1].Interface().(error)
			b.logger.Error("command execution failed", "type", t.String(), "error", err)
		} else {
			b.logger.Debug("command executed successfully", "type", t.String(), "result", res)
		}
		return res, err
	}

	if len(results) == 1 && !results[0].IsNil() {
		err := results[0].Interface().(error)
		b.logger.Error("command execution failed", "type", t.String(), "error", err)
		return "", err
	}

	b.logger.Debug("command executed successfully", "type", t.String())
	return "", nil
}

func extractID(val any) (string, error) {
	rv := reflect.ValueOf(val)

	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}

	if rv.Kind() != reflect.Struct {
		return "", NewCommandHandlerError("", ErrMsgInvalidResult)
	}

	rt := rv.Type()

	for i := 0; i < rt.NumField(); i++ {
		fieldType := rt.Field(i)
		fieldVal := rv.Field(i)

		if !fieldVal.CanInterface() {
			continue
		}

		if fieldType.Tag.Get("command") == "id" {
			return fmt.Sprintf("%v", fieldVal.Interface()), nil
		}
	}

	return "", NewCommandHandlerError("", ErrMsgCommandIDNotFound)
}
