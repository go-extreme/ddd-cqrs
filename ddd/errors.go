package ddd

import "errors"

var (
	// ErrInvalidEntity is returned when an entity is invalid.
	ErrInvalidEntity = errors.New("invalid entity")
	// ErrInvalidAggregate is returned when an aggregate is invalid.
	ErrInvalidAggregate = errors.New("invalid aggregate")
	// ErrInvalidEvent is returned when a domain event is invalid.
	ErrInvalidEvent = errors.New("invalid domain event")
)
