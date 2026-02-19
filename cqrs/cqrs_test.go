package cqrs

import (
	"context"
	"errors"
	"testing"

	"github.com/go-extreme/ddd-cqrs/ddd"
)

type mockCommand struct {
	Data string
}

type mockCommandHandler struct {
	Executed bool
}

func (h *mockCommandHandler) Handle(ctx context.Context, cmd mockCommand) error {
	h.Executed = true
	if cmd.Data == "error" {
		return errors.New("command error")
	}
	return nil
}

func TestCommandBus(t *testing.T) {
	bus := NewInMemCommandBus()
	handler := &mockCommandHandler{}

	err := bus.Register(mockCommand{}, handler)
	if err != nil {
		t.Fatalf("failed to register handler: %v", err)
	}

	ctx := context.Background()
	err = bus.Dispatch(ctx, mockCommand{Data: "test"})
	if err != nil {
		t.Errorf("failed to dispatch command: %v", err)
	}

	if !handler.Executed {
		t.Error("handler was not executed")
	}

	err = bus.Dispatch(ctx, mockCommand{Data: "error"})
	if err == nil {
		t.Error("expected error, got nil")
	}
}

type mockQuery struct {
	ID string
}

type mockQueryHandler struct{}

func (h *mockQueryHandler) Handle(ctx context.Context, q mockQuery) (string, error) {
	if q.ID == "error" {
		return "", errors.New("query error")
	}
	return "result-" + q.ID, nil
}

func TestQueryBus(t *testing.T) {
	bus := NewInMemQueryBus()
	handler := &mockQueryHandler{}

	err := bus.Register(mockQuery{}, handler)
	if err != nil {
		t.Fatalf("failed to register handler: %v", err)
	}

	ctx := context.Background()
	res, err := bus.Ask(ctx, mockQuery{ID: "123"})
	if err != nil {
		t.Errorf("failed to ask query: %v", err)
	}

	if res != "result-123" {
		t.Errorf("expected result-123, got %v", res)
	}

	_, err = bus.Ask(ctx, mockQuery{ID: "error"})
	if err == nil {
		t.Error("expected error, got nil")
	}
}

type mockDomainEvent struct {
	ddd.BaseEvent
	Name string
}

func (e mockDomainEvent) EventName() string {
	return e.Name
}

func TestEventBus(t *testing.T) {
	bus := NewInMemEventBus()
	var received bool

	bus.Subscribe("test-event", func(ctx context.Context, event ddd.DomainEvent) error {
		received = true
		return nil
	})

	ctx := context.Background()
	err := bus.Publish(ctx, mockDomainEvent{Name: "test-event"})
	if err != nil {
		t.Errorf("failed to publish event: %v", err)
	}

	if !received {
		t.Error("event was not received by subscriber")
	}
}
