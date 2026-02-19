package cqrs

import "fmt"

// HandlerError represents an error with handler registration or execution.
type HandlerError struct {
	Type    string // "command", "query", "event"
	Name    string // The name of the command/query/event
	Message string
}

func (e *HandlerError) Error() string {
	return fmt.Sprintf("%s handler error for %s: %s", e.Type, e.Name, e.Message)
}

// NewCommandHandlerError creates a new command handler error.
func NewCommandHandlerError(name, message string) *HandlerError {
	return &HandlerError{Type: "command", Name: name, Message: message}
}

// NewQueryHandlerError creates a new query handler error.
func NewQueryHandlerError(name, message string) *HandlerError {
	return &HandlerError{Type: "query", Name: name, Message: message}
}

// NewEventHandlerError creates a new event handler error.
func NewEventHandlerError(name, message string) *HandlerError {
	return &HandlerError{Type: "event", Name: name, Message: message}
}

// Error messages
const (
	ErrMsgInvalidResult     = "result is not a struct"
	ErrMsgCommandIDNotFound = "command id not found (missing id tag)"
	ErrMsgCommandNil        = "command cannot be nil"
	ErrMsgHandlerNil        = "handler cannot be nil"
	ErrMsgQueryNil          = "query cannot be nil"
	ErrMsgHandlerRegistered = "handler already registered"
	ErrMsgNoHandler         = "no handler registered"
	ErrMsgNoHandleMethod    = "handler does not have a Handle method"
)
