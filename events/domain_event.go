package events

import (
	"time"

	"github.com/go-extreme/ddd-cqrs/utils"
)

type DomainEventMetadata struct {
	eventID       string
	eventType     string
	occurredOn    time.Time
	version       int
	correlationID *string
	causationID   *string
}

func (d DomainEventMetadata) EventID() string {
	return d.eventID
}

func (d DomainEventMetadata) EventType() string {
	return d.eventType
}

func (d DomainEventMetadata) OccurredOn() time.Time {
	return d.occurredOn
}

func (d DomainEventMetadata) Version() int {
	return d.version
}

func (d DomainEventMetadata) CorrelationID() *string {
	return d.correlationID
}

func (d DomainEventMetadata) CausationID() *string {
	return d.causationID
}

type DomainEvent interface {
	Name() string
	EventType() string
	Metadata() DomainEventMetadata
	EventID() string
	OccurredOn() time.Time
	Version() int
	CorrelationID() *string
	CausationID() *string
	AggregateID() *utils.UniqueEntityID
	WithCorrelationID(id string) string
	WithCausationID(id string) string
	WithVersion(version int) int
	Equals(other DomainEvent) bool
}

type BaseDomainEvent struct {
	name     string
	metadata DomainEventMetadata
}

func NewBaseDomainEvent(name string, metadata *DomainEventMetadata) *BaseDomainEvent {
	if metadata == nil {
		metadata = &DomainEventMetadata{}
	}
	if metadata.eventID == "" {
		metadata.eventID = utils.NewUniqueID().Value()
	}
	if metadata.occurredOn.IsZero() {
		metadata.occurredOn = time.Now()
	}
	if metadata.version == 0 {
		metadata.version = 1
	}
	return &BaseDomainEvent{name: name, metadata: *metadata}
}

func (e *BaseDomainEvent) Name() string {
	return e.name
}

func (e *BaseDomainEvent) EventType() string {
	return e.metadata.eventType
}

func (e *BaseDomainEvent) Metadata() DomainEventMetadata {
	return e.metadata
}

func (e *BaseDomainEvent) EventID() string {
	return e.metadata.eventID
}

func (e *BaseDomainEvent) OccurredOn() time.Time {
	return e.metadata.occurredOn
}

func (e *BaseDomainEvent) Version() int {
	return e.metadata.version
}

func (e *BaseDomainEvent) CorrelationID() *string {
	return e.metadata.correlationID
}

func (e *BaseDomainEvent) CausationID() *string {
	return e.metadata.causationID
}

func (e *BaseDomainEvent) Equals(other DomainEvent) bool {
	if other == nil {
		return false
	}
	return e.EventID() == other.EventID()
}

func (e *BaseDomainEvent) WithCorrelationID(id string) string {
	e.metadata.correlationID = &id

	return id
}
func (e *BaseDomainEvent) WithCausationID(id string) string {
	e.metadata.causationID = &id
	return id
}
func (e *BaseDomainEvent) WithVersion(version int) int {
	e.metadata.version = version
	return version
}

func Cast[T any](e DomainEvent) T {
	return e.(T)
}
