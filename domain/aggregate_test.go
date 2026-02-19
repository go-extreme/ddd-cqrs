package domain

import (
	"testing"

	"github.com/go-extreme/ddd-cqrs/events"
	"github.com/go-extreme/ddd-cqrs/utils"
)

type testEvent struct {
	*events.BaseDomainEvent
	aggID *utils.UniqueEntityID
}

func (e *testEvent) AggregateID() *utils.UniqueEntityID {
	return e.aggID
}

func TestAggregateAddEvent(t *testing.T) {
	agg := NewAggregate("props")
	event := &testEvent{
		BaseDomainEvent: events.NewBaseDomainEvent("test", nil),
		aggID: agg.ID(),
	}

	agg.AddEvent(event)
	if len(agg.Events()) != 1 {
		t.Errorf("Expected 1 event, got %d", len(agg.Events()))
	}
}

func TestAggregateClearEvents(t *testing.T) {
	agg := NewAggregate("props")
	event := &testEvent{
		BaseDomainEvent: events.NewBaseDomainEvent("test", nil),
		aggID: agg.ID(),
	}

	agg.AddEvent(event)
	agg.ClearEvents()
	if len(agg.Events()) != 0 {
		t.Errorf("Expected 0 events, got %d", len(agg.Events()))
	}
}
