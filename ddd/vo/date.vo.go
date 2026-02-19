package vo

import (
	"fmt"
	"time"
)

// Date is a Value Object that represents a point in time.
// It provides various formatting options for date representation.
type Date struct {
	t time.Time
}

// NewDate creates a Date from a time.Time object.
// The time is normalized to UTC.
func NewDate(t time.Time) (Date, error) {
	if t.IsZero() {
		return Date{}, ErrInvalidDate
	}
	return Date{t: t.UTC()}, nil
}

// NewDateFromUnix creates a Date from a Unix timestamp (seconds since epoch).
func NewDateFromUnix(timestamp int64) (Date, error) {
	return Date{t: time.Unix(timestamp, 0).UTC()}, nil
}

// NewDateFromISO creates a Date from an ISO 8601 string (DateTime format).
// Returns ErrInvalidDate if the string cannot be parsed.
func NewDateFromISO(iso string) (Date, error) {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return Date{}, fmt.Errorf("%w: %v", ErrInvalidDate, err)
	}
	return Date{t: t.UTC()}, nil
}

// Now creates a Date representing the current time in UTC.
func Now() Date {
	return Date{t: time.Now().UTC()}
}

// IsValid checks if the date is valid (not zero).
func (d Date) IsValid() bool {
	return !d.t.IsZero()
}

// Time returns the underlying time.Time value.
func (d Date) Time() time.Time {
	return d.t
}

// Unix returns the Unix timestamp (seconds since epoch).
func (d Date) Unix() int64 {
	return d.t.Unix()
}

// Date returns the date in ISO 8601 format (YYYY-MM-DD).
func (d Date) Date() string {
	return d.t.Format("2006-01-02")
}

// DateTime returns the date in RFC 3339 format (ISO 8601 with time and timezone).
func (d Date) DateTime() string {
	return d.t.Format(time.RFC3339)
}

// String returns the date in RFC 3339 format.
func (d Date) String() string {
	return d.DateTime()
}

// Format returns the date in a custom format using Go's time layout.
func (d Date) Format(layout string) string {
	return d.t.Format(layout)
}

// YearMonth returns the date in YYYY-MM format.
func (d Date) YearMonth() string {
	return d.t.Format("2006-01")
}

// Timestamp returns the Unix timestamp as a string.
func (d Date) Timestamp() string {
	return fmt.Sprintf("%d", d.t.Unix())
}

// IsZero checks if the date is the zero value.
func (d Date) IsZero() bool {
	return d.t.IsZero()
}

// Before checks if this date is before another date.
func (d Date) Before(other Date) bool {
	return d.t.Before(other.t)
}

// After checks if this date is after another date.
func (d Date) After(other Date) bool {
	return d.t.After(other.t)
}

// Equals checks if two dates are equal.
func (d Date) Equals(other ValueObject) bool {
	otherDate, ok := other.(Date)
	if !ok {
		return false
	}
	return d.t.Equal(otherDate.t)
}

// Equal checks if two dates are equal (alias for backward compatibility).
func (d Date) Equal(other Date) bool {
	return d.t.Equal(other.t)
}

// Add adds a duration to the date and returns a new Date.
func (d Date) Add(duration time.Duration) Date {
	return Date{t: d.t.Add(duration)}
}

// Sub returns the duration between two dates.
func (d Date) Sub(other Date) time.Duration {
	return d.t.Sub(other.t)
}
