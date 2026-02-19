package domain

import (
	"github.com/go-extreme/ddd-cqrs/events"
	"github.com/go-extreme/ddd-cqrs/utils"
)

type IAggregate interface {
	IEntity
	Events() []events.DomainEvent
	ClearEvents()
	AddEvent(event events.DomainEvent)
}

type Aggregate struct {
	*Entity
	domainEvents []events.DomainEvent
}

func NewAggregate(props interface{}, id ...*utils.UniqueEntityID) *Aggregate {
	return &Aggregate{
		Entity:       NewEntity(props, id...),
		domainEvents: make([]events.DomainEvent, 0),
	}
}

func (a *Aggregate) AddEvent(event events.DomainEvent) {
	a.domainEvents = append(a.domainEvents, event)
	events.GetEventsManager().MarkAggregateForDispatch(a)
}

func (a *Aggregate) Events() []events.DomainEvent {
	return a.domainEvents
}

func (a *Aggregate) ClearEvents() {
	a.domainEvents = make([]events.DomainEvent, 0)
}
