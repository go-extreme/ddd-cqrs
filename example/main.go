package main

import (
	"context"
	"fmt"
	"log"

	"github.com/go-extreme/ddd-cqrs/domain"
	"github.com/go-extreme/ddd-cqrs/errors"
	"github.com/go-extreme/ddd-cqrs/events"
	"github.com/go-extreme/ddd-cqrs/utils"
)

// Money value Object
type Money struct {
	*domain.BaseValueObject
	amount   float64
	currency string
}

func NewMoney(amount float64, currency string) *Money {
	return &Money{
		BaseValueObject: domain.NewBaseValueObject(map[string]interface{}{
			"amount":   amount,
			"currency": currency,
		}),
		amount:   amount,
		currency: currency,
	}
}

// OrderItem Entity
type OrderItem struct {
	*domain.Entity
	productID string
	quantity  int
	price     *Money
}

func NewOrderItem(productID string, quantity int, price *Money) *OrderItem {
	return &OrderItem{
		Entity:    domain.NewEntity(nil),
		productID: productID,
		quantity:  quantity,
		price:     price,
	}
}

// Order Aggregate
type Order struct {
	*domain.Aggregate
	customerID string
	items      []*OrderItem
}

func NewOrder(customerID string, items []*OrderItem) *Order {
	order := &Order{
		Aggregate:  domain.NewAggregate(nil),
		customerID: customerID,
		items:      items,
	}

	e := NewOrderPlacedEvent(order)
	e.WithVersion(22)
	e.WithCorrelationID("123213123")
	e.WithCausationID("22222")

	order.AddEvent(e)
	return order
}

// OrderPlacedEvent
type OrderPlacedEvent struct {
	*events.BaseDomainEvent
	order *Order
}

func NewOrderPlacedEvent(order *Order) *OrderPlacedEvent {
	return &OrderPlacedEvent{
		BaseDomainEvent: events.NewBaseDomainEvent("order.placed", nil),
		order:           order,
	}
}

func (e *OrderPlacedEvent) AggregateID() *utils.UniqueEntityID {
	return e.order.ID()
}

// Event Listener
type OnOrderPlaced struct {
	*events.BaseEventListener
}

func NewOnOrderPlaced() *OnOrderPlaced {

	options := &events.EventHandlerOptions{}

	options.SetAsync(false)
	options.SetPriority(-1)
	options.SetMaxRetryAttempts(2)
	options.SetRetryDelayMs(100)
	listener := &OnOrderPlaced{
		BaseEventListener: events.NewBaseEventListener("order.placed", options),
	}
	events.GetEventsManager().RegisterListener(listener)
	return listener
}

func (l *OnOrderPlaced) Handle(ctx context.Context, event events.DomainEvent) error {

	orderPlaced := events.Cast[*OrderPlacedEvent](event)
	fmt.Printf("✓ Order placed event handled: %v\n", orderPlaced.order)
	return nil
}

// In-memory repository for demo
var orderStore = make(map[string]*Order)

// Command
type PlaceOrderCommand struct{}

func (c *PlaceOrderCommand) Execute(ctx context.Context, data map[string]interface{}) (*utils.UniqueEntityID, *errors.DomainError) {
	customerID := data["customerID"].(string)

	items := []*OrderItem{
		NewOrderItem("product-1", 2, NewMoney(10.0, "USD")),
		NewOrderItem("product-2", 1, NewMoney(20.0, "USD")),
	}

	order := NewOrder(customerID, items)
	orderStore[order.ID().String()] = order

	if err := events.GetEventsManager().DispatchAggregateEvents(ctx, order.ID()); err != nil {
		return nil, errors.NewUnexpected(err.Error())
	}

	return order.ID(), nil
}

// Query
type GetOrderQuery struct {
}

type OrderDTO struct {
	ID         string
	CustomerID string
	ItemCount  int
}

func (q *GetOrderQuery) Ask(ctx context.Context, data map[string]interface{}) (*OrderDTO, *errors.DomainError) {
	orderID := data["orderID"].(string)

	order, exists := orderStore[orderID]
	if !exists {
		return nil, errors.NewNotFound("Order not found")
	}

	return &OrderDTO{
		ID:         order.ID().String(),
		CustomerID: order.customerID,
		ItemCount:  len(order.items),
	}, nil
}

func main() {
	NewOnOrderPlaced()
	ctx := context.Background()

	// Ask command
	cmd := &PlaceOrderCommand{}
	orderID, err := cmd.Execute(ctx, map[string]interface{}{
		"customerID": "customer-123",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ Order created: %s\n", orderID.String())

	// Ask query
	query := &GetOrderQuery{}
	orderDTO, err := query.Ask(ctx, map[string]interface{}{
		"orderID": orderID.String(),
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✓ Order retrieved: ID=%s, Customer=%s, Items=%d\n",
		orderDTO.ID, orderDTO.CustomerID, orderDTO.ItemCount)
}
