package cqrs

import "time"

// BusConfig holds configuration options for command/query/event buses.
type BusConfig struct {
	Logger  Logger
	Timeout time.Duration
}
