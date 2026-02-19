package cqrs

import (
	"context"
	"testing"
)

type benchCommand struct {
	ID   string
	Data string
}

type benchCommandHandler struct{}

func (h *benchCommandHandler) Handle(ctx context.Context, cmd benchCommand) error {
	return nil
}

type benchCommandWithResult struct {
	ID string
}

type benchCommandResult struct {
	ResultID string `command:"id"`
}

type benchCommandWithResultHandler struct{}

func (h *benchCommandWithResultHandler) Handle(ctx context.Context, cmd benchCommandWithResult) (benchCommandResult, error) {
	return benchCommandResult{ResultID: cmd.ID}, nil
}

func BenchmarkCommandBus_Register(b *testing.B) {
	handler := &benchCommandHandler{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus := NewInMemCommandBus()
		bus.Register(benchCommand{}, handler)
	}
}

func BenchmarkCommandBus_Dispatch(b *testing.B) {
	bus := NewInMemCommandBus()
	handler := &benchCommandHandler{}
	bus.Register(benchCommand{}, handler)
	ctx := context.Background()
	cmd := benchCommand{ID: "test-id", Data: "test-data"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.Dispatch(ctx, cmd)
	}
}

func BenchmarkCommandBus_Handle(b *testing.B) {
	bus := NewInMemCommandBus()
	handler := &benchCommandWithResultHandler{}
	bus.Register(benchCommandWithResult{}, handler)
	ctx := context.Background()
	cmd := benchCommandWithResult{ID: "test-id"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.Handle(ctx, cmd)
	}
}

func BenchmarkCommandBus_Parallel(b *testing.B) {
	bus := NewInMemCommandBus()
	handler := &benchCommandHandler{}
	bus.Register(benchCommand{}, handler)
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		cmd := benchCommand{ID: "test-id", Data: "test-data"}
		for pb.Next() {
			bus.Dispatch(ctx, cmd)
		}
	})
}
