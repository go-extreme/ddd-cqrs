package cqrs

import (
	"context"
	"testing"
)

type benchQuery struct {
	ID string
}

type benchQueryResult struct {
	ID   string
	Name string
	Age  int
}

type benchQueryHandler struct{}

func (h *benchQueryHandler) Handle(ctx context.Context, q benchQuery) (benchQueryResult, error) {
	return benchQueryResult{
		ID:   q.ID,
		Name: "Test User",
		Age:  30,
	}, nil
}

func BenchmarkQueryBus_Register(b *testing.B) {
	handler := &benchQueryHandler{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus := NewInMemQueryBus()
		bus.Register(benchQuery{}, handler)
	}
}

func BenchmarkQueryBus_Ask(b *testing.B) {
	bus := NewInMemQueryBus()
	handler := &benchQueryHandler{}
	bus.Register(benchQuery{}, handler)
	ctx := context.Background()
	query := benchQuery{ID: "test-id"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.Ask(ctx, query)
	}
}

func BenchmarkQueryBus_Parallel(b *testing.B) {
	bus := NewInMemQueryBus()
	handler := &benchQueryHandler{}
	bus.Register(benchQuery{}, handler)
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		query := benchQuery{ID: "test-id"}
		for pb.Next() {
			bus.Ask(ctx, query)
		}
	})
}
