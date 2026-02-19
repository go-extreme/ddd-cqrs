package cqrs

import "context"

// Command represents an intent to change state in the system.
// Commands are imperative and should be named with verbs (e.g., CreateUser, UpdateOrder).
type Command interface{}

// CommandHandler handles a specific command type.
// Implement this interface for each command in your application.
type CommandHandler[T Command] interface {
	Handle(ctx context.Context, cmd T) error
}

// CommandResult represents allowed return types for command results.
type CommandResult interface {
	~int | ~string | ~int64 | ~int8 | ~float32 | ~float64 | ~int16 | ~int32
}

// CommandHandlerWithResult handles a specific command type and returns a result.
// Use this when you need to return data from command execution (e.g., created ID).
type CommandHandlerWithResult[T Command, R CommandResult] interface {
	Handle(ctx context.Context, cmd T) (R, error)
}

// CommandBus dispatches commands to their registered handlers.
type CommandBus interface {
	Dispatch(ctx context.Context, cmd Command) error
	Handle(ctx context.Context, cmd Command) (string, error)
	Register(cmd Command, handler any) error
}
