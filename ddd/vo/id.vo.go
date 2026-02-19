package vo

import (
	"fmt"
	"strconv"
)

// ID is a Value Object that represents a unique identifier.
// It provides a unified way to handle both string and numeric IDs.
type ID struct {
	value string
}

// NewIDFromString creates an ID from a string value.
// Returns error if the string is empty.
func NewIDFromString(v string) (ID, error) {
	if v == "" {
		return ID{}, ErrInvalidID
	}
	return ID{value: v}, nil
}

// NewIDFromInt64 creates an ID from an int64 value.
func NewIDFromInt64(v int64) (ID, error) {
	return ID{value: strconv.FormatInt(v, 10)}, nil
}

// String returns the string representation of the ID.
func (id ID) String() string {
	return id.value
}

// Int64 attempts to parse the ID as an int64.
// Returns ErrInvalidID if the ID cannot be converted.
func (id ID) Int64() (int64, error) {
	val, err := strconv.ParseInt(id.value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalidID, err)
	}
	return val, nil
}

// IsValid checks if the ID is valid (not empty).
func (id ID) IsValid() bool {
	return id.value != ""
}

// IsEmpty checks if the ID is empty.
func (id ID) IsEmpty() bool {
	return id.value == ""
}

// Equals checks if two IDs are equal.
func (id ID) Equals(other ValueObject) bool {
	otherID, ok := other.(ID)
	if !ok {
		return false
	}
	return id.value == otherID.value
}
