package vo

import "errors"

var (
	// ErrInvalidID is returned when an ID format is invalid.
	ErrInvalidID = errors.New("invalid id format")
	// ErrInvalidDate is returned when a date format is invalid.
	ErrInvalidDate = errors.New("invalid date format")
)
