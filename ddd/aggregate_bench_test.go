package ddd

import (
	"testing"
)

type benchDomainEvent struct {
	BaseEvent
	ID   string
	Data string
}

func (e benchDomainEvent) EventName() string {
	return "bench.event"
}

func BenchmarkAggregate_NewBaseAggregate(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewBaseAggregateWithID("test-id")
	}
}

func BenchmarkAggregate_AddEvent(b *testing.B) {
	agg := NewBaseAggregateWithID("test-id")
	event := benchDomainEvent{
		BaseEvent: NewBaseEvent(),
		ID:        "event-id",
		Data:      "test-data",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		agg.AddEvent(event)
	}
}

func BenchmarkAggregate_Events(b *testing.B) {
	agg := NewBaseAggregateWithID("test-id")
	for i := 0; i < 10; i++ {
		agg.AddEvent(benchDomainEvent{
			BaseEvent: NewBaseEvent(),
			ID:        "event-id",
			Data:      "test-data",
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		agg.Events()
	}
}

func BenchmarkAggregate_AddMultipleEvents(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		agg := NewBaseAggregateWithID("test-id")
		for j := 0; j < 100; j++ {
			agg.AddEvent(benchDomainEvent{
				BaseEvent: NewBaseEvent(),
				ID:        "event-id",
				Data:      "test-data",
			})
		}
	}
}
