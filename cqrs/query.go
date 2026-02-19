package cqrs

import "context"

// Query represents a request for information without side effects.
// Queries should be named with nouns (e.g., GetUserByID, ListOrders).
type Query interface{}

// QueryHandler handles a specific query type and returns a result.
// Implement this interface for each query in your application.
type QueryHandler[Q Query, R any] interface {
	Handle(ctx context.Context, query Q) (R, error)
}

// QueryBus dispatches queries to their registered handlers.
type QueryBus interface {
	Ask(ctx context.Context, query Query) (any, error)
	Register(query Query, handler any) error
}
