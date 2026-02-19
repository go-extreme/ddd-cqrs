# DDD-CQRS Go Framework

A lightweight, production-ready Go implementation of Domain-Driven Design (DDD) and Command Query Responsibility Segregation (CQRS) patterns.

## Why DDD-CQRS?

Domain-Driven Design helps you build maintainable software by:
- Aligning code with business logic
- Enforcing clear boundaries between domains
- Making complex business rules explicit and testable
- Reducing coupling through event-driven architecture

## Installation

```bash
go get github.com/go-extreme/ddd-cqrs
```

Requires Go 1.24+

## Core Concepts

### Building Blocks

- **Value Objects**: Immutable objects defined by their attributes (e.g., Money, Email)
- **Entities**: Objects with unique identity that persist over time (e.g., User, Product)
- **Aggregates**: Clusters of entities with a root that enforces invariants (e.g., Order with OrderItems)
- **Domain Events**: Record of something that happened in the domain (e.g., OrderPlaced)
- **Commands**: Requests to change system state (e.g., PlaceOrder)
- **Queries**: Requests to retrieve data without side effects (e.g., GetOrderById)

### Event System

- Singleton EventsManager for centralized event handling
- Automatic event dispatching from aggregates
- Retry mechanism with configurable attempts and delays
- Async/sync event processing support
- Event correlation and causation tracking

## Features

- ✅ Type-safe domain primitives
- 🎯 CQRS command/query separation
- 🔄 Event-driven architecture with built-in event manager
- 🏗️ Aggregate root pattern with automatic event tracking
- 🛡️ Domain error handling with typed errors
- 🔍 Guard clauses for validation
- 🆔 Unique entity IDs with UUID support
- 📦 Zero external dependencies (except google/uuid)

## Quick Start

### 1. Define Value Objects

```go
package main

import "github.com/go-extreme/ddd-cqrs/domain"

type MoneyProps struct {
    Amount   float64
    Currency string
}

type Money struct {
    *domain.BaseValueObject
    props MoneyProps
}

func NewMoney(amount float64, currency string) *Money {
    props := MoneyProps{Amount: amount, Currency: currency}
    return &Money{
        BaseValueObject: domain.NewBaseValueObject(props),
        props:          props,
    }
}

func (m *Money) Amount() float64 {
    return m.props.Amount
}

func (m *Money) Currency() string {
    return m.props.Currency
}
```

### 2. Create Entities

```go
package main

import "github.com/go-extreme/ddd-cqrs/domain"

type OrderItemProps struct {
    ProductID string
    Quantity  int
    Price     *Money
}

type OrderItem struct {
    *domain.Entity
    props OrderItemProps
}

func NewOrderItem(props OrderItemProps, id ...*domain.UniqueEntityID) *OrderItem {
    return &OrderItem{
        Entity: domain.NewEntity(props, id...),
        props:  props,
    }
}

func (o *OrderItem) ProductID() string {
    return o.props.ProductID
}

func (o *OrderItem) Quantity() int {
    return o.props.Quantity
}

func (o *OrderItem) Price() *Money {
    return o.props.Price
}
```

### 3. Build Aggregates

```go
package main

import (
    "github.com/go-extreme/ddd-cqrs/domain"
    "github.com/go-extreme/ddd-cqrs/events"
)

type OrderProps struct {
    CustomerID string
    Items      []*OrderItem
}

type Order struct {
    *domain.Aggregate
    props OrderProps
}

func NewOrder(props OrderProps, id ...*domain.UniqueEntityID) *Order {
    order := &Order{
        Aggregate: domain.NewAggregate(props, id...),
        props:     props,
    }
    
    if len(id) == 0 {
        order.AddEvent(NewOrderPlacedEvent(order))
    }
    
    return order
}

func (o *Order) CustomerID() string {
    return o.props.CustomerID
}

func (o *Order) Items() []*OrderItem {
    return o.props.Items
}

func (o *Order) AddItem(item *OrderItem) {
    o.props.Items = append(o.props.Items, item)
}
```

### 4. Emit Domain Events

```go
package main

import (
    "github.com/go-extreme/ddd-cqrs/domain"
    "github.com/go-extreme/ddd-cqrs/events"
)

type OrderPlacedEvent struct {
    *events.BaseDomainEvent
    order *Order
}

func NewOrderPlacedEvent(order *Order) *OrderPlacedEvent {
    return &OrderPlacedEvent{
        BaseDomainEvent: events.NewBaseDomainEvent("order.placed", nil),
        order:          order,
    }
}

func (e *OrderPlacedEvent) AggregateID() *domain.UniqueEntityID {
    return e.order.ID()
}

func (e *OrderPlacedEvent) Order() *Order {
    return e.order
}

func (e *OrderPlacedEvent) WithCorrelationID(id string) string {
    return e.BaseDomainEvent.WithCorrelationID(id)
}

func (e *OrderPlacedEvent) WithCausationID(id string) string {
    return e.BaseDomainEvent.WithCausationID(id)
}

func (e *OrderPlacedEvent) WithVersion(version int) int {
    return e.BaseDomainEvent.WithVersion(version)
}
```

### 5. Handle Events with Listeners

```go
package main

import (
    "context"
    "fmt"
    
    "github.com/go-extreme/ddd-cqrs/events"
)

type OnOrderPlaced struct {
    *events.BaseEventListener
}

func NewOnOrderPlaced() *OnOrderPlaced {
    listener := &OnOrderPlaced{}
    listener.BaseEventListener = events.NewBaseEventListener("order.placed", nil)
    return listener
}

func (l *OnOrderPlaced) Handle(ctx context.Context, event events.DomainEvent) error {
    orderEvent, ok := event.(*OrderPlacedEvent)
    if !ok {
        return fmt.Errorf("invalid event type")
    }
    
    // Send email, update read model, trigger external API, etc.
    fmt.Printf("Order placed: %s\n", orderEvent.Order().ID().String())
    return nil
}

// Register listener
func init() {
    events.GetEventsManager().RegisterListener(NewOnOrderPlaced())
}
```

### 6. Implement Commands (CQRS)

```go
package main

import (
    "context"
    
    "github.com/go-extreme/ddd-cqrs/app"
    "github.com/go-extreme/ddd-cqrs/domain"
    "github.com/go-extreme/ddd-cqrs/errors"
)

type PlaceOrderCommand struct{}

type PlaceOrderInput struct {
    CustomerID string
    Items      []OrderItemInput
}

type OrderItemInput struct {
    ProductID string
    Quantity  int
    Price     float64
    Currency  string
}

func (c *PlaceOrderCommand) Execute(ctx context.Context, payload interface{}) (*domain.UniqueEntityID, *errors.DomainError) {
    input, ok := payload.(*PlaceOrderInput)
    if !ok {
        return nil, errors.NewBadRequest("invalid input")
    }
    
    items := make([]*OrderItem, 0, len(input.Items))
    for _, item := range input.Items {
        orderItem := NewOrderItem(OrderItemProps{
            ProductID: item.ProductID,
            Quantity:  item.Quantity,
            Price:     NewMoney(item.Price, item.Currency),
        })
        items = append(items, orderItem)
    }
    
    order := NewOrder(OrderProps{
        CustomerID: input.CustomerID,
        Items:      items,
    })
    
    // Save to repository
    // repository.Save(order)
    
    // Dispatch domain events
    if err := events.GetEventsManager().DispatchAggregateEvents(ctx, order.ID()); err != nil {
        return nil, errors.NewUnexpected(err.Error())
    }
    
    return order.ID(), nil
}
```

### 7. Implement Queries (CQRS)

```go
type GetOrderQuery struct{}

type GetOrderInput struct {
    OrderID string
}

func (q *GetOrderQuery) Execute(ctx context.Context, payload interface{}) (interface{}, *errors.DomainError) {
    input, ok := payload.(*GetOrderInput)
    if !ok {
        return nil, errors.NewBadRequest("invalid input")
    }
    
    // Fetch from read model or repository
    // order := repository.FindByID(input.OrderID)
    
    return nil, nil
}
```

## Advanced Features

### Guard Clauses

```go
import "github.com/go-extreme/ddd-cqrs/utils"

func NewEmail(value string) (*Email, error) {
    if err := utils.Guard.AgainstNullOrEmpty(value, "email"); err != nil {
        return nil, err
    }
    // Additional validation...
    return &Email{value: value}, nil
}
```

### Event Correlation & Causation

```go
event := NewOrderPlacedEvent(order)
event.WithCorrelationID("request-123")  // Track across services
event.WithCausationID("payment-completed-456")  // Track event chain
```

### Custom Event Options

```go
options := &events.EventHandlerOptions{
    Async:            false,  // Synchronous processing
    Priority:         10,     // Higher priority
    MaxRetryAttempts: 5,      // More retries
    RetryDelayMs:     2000,   // Longer delay
}
listener := events.NewBaseEventListener("order.placed", options)
```

## Architecture Patterns

### Typical Project Structure

```
project/
├── domain/
│   ├── order/
│   │   ├── aggregate.go      # Order aggregate
│   │   ├── entity.go         # OrderItem entity
│   │   ├── value_objects.go  # Money, Address
│   │   ├── events.go         # OrderPlaced, OrderShipped
│   │   └── repository.go     # Repository interface
│   └── customer/
├── application/
│   ├── commands/
│   │   └── place_order.go
│   └── queries/
│       └── get_order.go
├── infrastructure/
│   ├── persistence/
│   └── messaging/
└── main.go
```

### Best Practices

1. **Keep aggregates small** - Only include entities that must be consistent
2. **Use events for communication** - Decouple bounded contexts
3. **Validate in constructors** - Ensure invariants from creation
4. **Immutable value objects** - Prevent unexpected mutations
5. **Command handlers are transactional** - One command = one transaction
6. **Queries don't modify state** - Pure read operations

## Error Handling

```go
import "github.com/go-extreme/ddd-cqrs/errors"

// Available error types
errors.NewBadRequest("Invalid input")
errors.NewNotFound("Order not found")
errors.NewConflict("Order already exists")
errors.NewValidation("Email format invalid", "email must contain @")
errors.NewUnexpected("Database connection failed")
```

## Testing

```go
func TestOrderPlacement(t *testing.T) {
    // Arrange
    order := NewOrder(OrderProps{CustomerID: "123"})
    
    // Act
    order.AddItem(NewOrderItem(...))
    
    // Assert
    events := order.Events()
    if len(events) != 1 {
        t.Errorf("expected 1 event, got %d", len(events))
    }
}
```

## Contributing

Contributions welcome! Please open an issue or PR.

## License

ISC © [Eon Dental](https://eondental.com)
