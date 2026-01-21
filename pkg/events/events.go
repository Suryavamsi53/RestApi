package events

import (
	"sync"
	"time"

	"github.com/suryavamsivaggu/restapi/internal/model"
)

// EventType represents the type of event
type EventType string

const (
	OrderCreatedEvent EventType = "order.created"
	OrderUpdatedEvent EventType = "order.updated"
	OrderDeletedEvent EventType = "order.deleted"
)

// Event represents an event in the system
type Event struct {
	Type      EventType
	Timestamp time.Time
	Data      interface{}
}

// OrderEventData represents order-specific event data
type OrderEventData struct {
	Order *model.Order
	Error error
}

// EventBus manages event publishing and subscription
type EventBus struct {
	subscribers map[EventType][]chan Event
	mu          sync.RWMutex
}

// NewEventBus creates a new event bus
func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[EventType][]chan Event),
	}
}

// Subscribe subscribes to a specific event type
func (eb *EventBus) Subscribe(eventType EventType, bufferSize int) chan Event {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	ch := make(chan Event, bufferSize)
	eb.subscribers[eventType] = append(eb.subscribers[eventType], ch)
	return ch
}

// Publish publishes an event to all subscribers
func (eb *EventBus) Publish(event Event) {
	eb.mu.RLock()
	subscribers, exists := eb.subscribers[event.Type]
	eb.mu.RUnlock()

	if !exists {
		return
	}

	// Send to all subscribers non-blocking
	for _, ch := range subscribers {
		select {
		case ch <- event:
		default:
			// Channel full, skip to prevent blocking
		}
	}
}

// Close closes all subscriber channels
func (eb *EventBus) Close() {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	for _, subscribers := range eb.subscribers {
		for _, ch := range subscribers {
			close(ch)
		}
	}
	eb.subscribers = make(map[EventType][]chan Event)
}
