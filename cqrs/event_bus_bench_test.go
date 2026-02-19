package cqrs

import (
	"context"
	"testing"

	"github.com/go-extreme/ddd-cqrs/ddd"
)

type benchEvent struct {
	ddd.BaseEvent
	ID   string
	Data string
}

func (e benchEvent) EventName() string {
	return "bench.event"
}

func BenchmarkEventBus_Subscribe(b *testing.B) {
	handler := func(ctx context.Context, event ddd.DomainEvent) error {
		return nil
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus := NewInMemEventBus()
		bus.Subscribe("bench.event", handler)
	}
}

func BenchmarkEventBus_Publish_SingleEvent(b *testing.B) {
	bus := NewInMemEventBus()
	bus.Subscribe("bench.event", func(ctx context.Context, event ddd.DomainEvent) error {
		return nil
	})
	ctx := context.Background()
	event := benchEvent{
		BaseEvent: ddd.NewBaseEvent(),
		ID:        "test-id",
		Data:      "test-data",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.Publish(ctx, event)
	}
}

func BenchmarkEventBus_Publish_MultipleEvents(b *testing.B) {
	bus := NewInMemEventBus()
	bus.Subscribe("bench.event", func(ctx context.Context, event ddd.DomainEvent) error {
		return nil
	})
	ctx := context.Background()
	events := []ddd.DomainEvent{
		benchEvent{BaseEvent: ddd.NewBaseEvent(), ID: "1", Data: "data1"},
		benchEvent{BaseEvent: ddd.NewBaseEvent(), ID: "2", Data: "data2"},
		benchEvent{BaseEvent: ddd.NewBaseEvent(), ID: "3", Data: "data3"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.Publish(ctx, events...)
	}
}

func BenchmarkEventBus_Publish_MultipleSubscribers(b *testing.B) {
	bus := NewInMemEventBus()
	handler := func(ctx context.Context, event ddd.DomainEvent) error {
		return nil
	}
	bus.Subscribe("bench.event", handler)
	bus.Subscribe("bench.event", handler)
	bus.Subscribe("bench.event", handler)

	ctx := context.Background()
	event := benchEvent{
		BaseEvent: ddd.NewBaseEvent(),
		ID:        "test-id",
		Data:      "test-data",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.Publish(ctx, event)
	}
}

func BenchmarkEventBus_Parallel(b *testing.B) {
	bus := NewInMemEventBus()
	bus.Subscribe("bench.event", func(ctx context.Context, event ddd.DomainEvent) error {
		return nil
	})
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		event := benchEvent{
			BaseEvent: ddd.NewBaseEvent(),
			ID:        "test-id",
			Data:      "test-data",
		}
		for pb.Next() {
			bus.Publish(ctx, event)
		}
	})
}
