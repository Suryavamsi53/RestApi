package repository

import (
	"errors"
	"sync"

	"github.com/suryavamsivaggu/restapi/internal/model"
)

// OrderRepository defines the interface for order data access
type OrderRepository interface {
	CreateOrder(order *model.Order) error
	GetOrderByID(id string) (*model.Order, error)
	ListOrders() ([]*model.Order, error)
}

// InMemoryOrderRepository is an in-memory implementation of OrderRepository
type InMemoryOrderRepository struct {
	mu     sync.RWMutex
	orders map[string]*model.Order
}

// NewInMemoryOrderRepository creates a new in-memory order repository
func NewInMemoryOrderRepository() *InMemoryOrderRepository {
	return &InMemoryOrderRepository{
		orders: make(map[string]*model.Order),
	}
}

// CreateOrder adds a new order to the repository
func (r *InMemoryOrderRepository) CreateOrder(order *model.Order) error {
	if order == nil {
		return errors.New("order cannot be nil")
	}

	if order.ID == "" {
		return errors.New("order ID is required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if order already exists
	if _, exists := r.orders[order.ID]; exists {
		return errors.New("order with this ID already exists")
	}

	r.orders[order.ID] = order
	return nil
}

// GetOrderByID retrieves an order by its ID
func (r *InMemoryOrderRepository) GetOrderByID(id string) (*model.Order, error) {
	if id == "" {
		return nil, errors.New("order ID is required")
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	order, exists := r.orders[id]
	if !exists {
		return nil, errors.New("order not found")
	}

	// Return a copy to prevent external modifications
	orderCopy := *order
	return &orderCopy, nil
}

// ListOrders retrieves all orders
func (r *InMemoryOrderRepository) ListOrders() ([]*model.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	orders := make([]*model.Order, 0, len(r.orders))
	for _, order := range r.orders {
		// Copy each order to prevent external modifications
		orderCopy := *order
		orders = append(orders, &orderCopy)
	}

	return orders, nil
}
