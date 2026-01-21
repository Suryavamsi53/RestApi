package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/suryavamsivaggu/restapi/internal/model"
	"github.com/suryavamsivaggu/restapi/internal/repository"
	"github.com/suryavamsivaggu/restapi/pkg/events"
)

// OrderService handles order business logic
type OrderService struct {
	repo     repository.OrderRepository
	eventBus *events.EventBus
}

// Order is exported as a type alias for model.Order
type Order = model.Order

// NewOrderService creates a new order service
func NewOrderService(repo repository.OrderRepository) *OrderService {
	return &OrderService{
		repo:     repo,
		eventBus: events.NewEventBus(),
	}
}

// NewOrderServiceWithEventBus creates a new order service with an existing event bus
func NewOrderServiceWithEventBus(repo repository.OrderRepository, eventBus *events.EventBus) *OrderService {
	return &OrderService{
		repo:     repo,
		eventBus: eventBus,
	}
}

// GetEventBus returns the event bus
func (s *OrderService) GetEventBus() *events.EventBus {
	return s.eventBus
}

// CreateOrderRequest represents the request to create an order
type CreateOrderRequest struct {
	Product  string  `json:"product"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
	Currency string  `json:"currency"`
}

// CreateOrder creates a new order with validation and business logic
func (s *OrderService) CreateOrder(req *CreateOrderRequest) (*model.Order, error) {
	// Validate input
	if req == nil {
		return nil, errors.New("create order request cannot be nil")
	}

	if err := s.validateOrderRequest(req); err != nil {
		return nil, err
	}

	// Generate unique order ID
	orderID := generateOrderID()

	// Calculate total
	total := float64(req.Quantity) * req.Price

	// Create order with default values
	order := &model.Order{
		ID:        orderID,
		Product:   req.Product,
		Quantity:  req.Quantity,
		Price:     req.Price,
		Total:     total,
		Status:    "pending", // Default status
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Persist to repository
	if err := s.repo.CreateOrder(order); err != nil {
		// Publish error event
		s.eventBus.Publish(events.Event{
			Type:      events.OrderCreatedEvent,
			Timestamp: time.Now(),
			Data: events.OrderEventData{
				Order: order,
				Error: err,
			},
		})
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Publish success event
	s.eventBus.Publish(events.Event{
		Type:      events.OrderCreatedEvent,
		Timestamp: time.Now(),
		Data: events.OrderEventData{
			Order: order,
			Error: nil,
		},
	})

	return order, nil
}

// GetOrderByID retrieves an order by ID
func (s *OrderService) GetOrderByID(id string) (*model.Order, error) {
	if id == "" {
		return nil, errors.New("order ID cannot be empty")
	}

	order, err := s.repo.GetOrderByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve order: %w", err)
	}

	return order, nil
}

// ListOrders retrieves all orders
func (s *OrderService) ListOrders() ([]*model.Order, error) {
	orders, err := s.repo.ListOrders()
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}

	return orders, nil
}

// validateOrderRequest validates the order request
func (s *OrderService) validateOrderRequest(req *CreateOrderRequest) error {
	// Validate product
	if strings.TrimSpace(req.Product) == "" {
		return errors.New("product name is required")
	}

	if len(req.Product) > 255 {
		return errors.New("product name must not exceed 255 characters")
	}

	// Validate quantity
	if req.Quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	if req.Quantity > 999999 {
		return errors.New("quantity exceeds maximum allowed value")
	}

	// Validate price
	if req.Price < 0 {
		return errors.New("price cannot be negative")
	}

	if req.Price > 999999999.99 {
		return errors.New("price exceeds maximum allowed value")
	}

	// Validate currency
	if err := s.validateCurrency(req.Currency); err != nil {
		return err
	}

	return nil
}

// validateCurrency validates the currency code
func (s *OrderService) validateCurrency(currency string) error {
	// Common supported currencies
	validCurrencies := map[string]bool{
		"USD": true,
		"EUR": true,
		"GBP": true,
		"JPY": true,
		"AUD": true,
		"CAD": true,
		"CHF": true,
		"INR": true,
	}

	currency = strings.ToUpper(strings.TrimSpace(currency))

	if currency == "" {
		return errors.New("currency is required")
	}

	if len(currency) != 3 {
		return errors.New("currency must be a 3-character code (e.g., USD, EUR)")
	}

	if !validCurrencies[currency] {
		return fmt.Errorf("unsupported currency: %s", currency)
	}

	return nil
}

// generateOrderID generates a unique order ID using UUID
func generateOrderID() string {
	return fmt.Sprintf("ORD-%s", uuid.New().String()[:8])
}
