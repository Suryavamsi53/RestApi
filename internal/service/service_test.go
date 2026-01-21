package service

import (
	"testing"

	"github.com/suryavamsivaggu/restapi/internal/repository"
)

// TestCreateOrderSuccess tests successful order creation
func TestCreateOrderSuccess(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	req := &CreateOrderRequest{
		Product:  "Laptop",
		Quantity: 2,
		Price:    999.99,
		Currency: "USD",
	}

	order, err := service.CreateOrder(req)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if order == nil {
		t.Fatal("Expected order, got nil")
	}

	if order.Product != "Laptop" {
		t.Errorf("Expected product 'Laptop', got '%s'", order.Product)
	}

	if order.Quantity != 2 {
		t.Errorf("Expected quantity 2, got %d", order.Quantity)
	}

	if order.Price != 999.99 {
		t.Errorf("Expected price 999.99, got %.2f", order.Price)
	}

	if order.Total != 1999.98 {
		t.Errorf("Expected total 1999.98, got %.2f", order.Total)
	}

	if order.Status != "pending" {
		t.Errorf("Expected status 'pending', got '%s'", order.Status)
	}

	if order.ID == "" {
		t.Error("Expected non-empty order ID")
	}
}

// TestCreateOrderEmptyProduct tests validation for empty product
func TestCreateOrderEmptyProduct(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	req := &CreateOrderRequest{
		Product:  "",
		Quantity: 1,
		Price:    100.0,
		Currency: "USD",
	}

	_, err := service.CreateOrder(req)
	if err == nil {
		t.Fatal("Expected error for empty product, got nil")
	}

	if err.Error() != "product name is required" {
		t.Errorf("Expected 'product name is required', got '%v'", err)
	}
}

// TestCreateOrderInvalidQuantity tests validation for invalid quantity
func TestCreateOrderInvalidQuantity(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	tests := []struct {
		quantity int
		expected string
	}{
		{-1, "quantity must be greater than 0"},
		{0, "quantity must be greater than 0"},
		{1000000, "quantity exceeds maximum allowed value"},
	}

	for _, tt := range tests {
		req := &CreateOrderRequest{
			Product:  "Product",
			Quantity: tt.quantity,
			Price:    100.0,
			Currency: "USD",
		}

		_, err := service.CreateOrder(req)
		if err == nil {
			t.Fatalf("Expected error for quantity %d, got nil", tt.quantity)
		}

		if err.Error() != tt.expected {
			t.Errorf("For quantity %d: expected '%s', got '%s'", tt.quantity, tt.expected, err.Error())
		}
	}
}

// TestCreateOrderInvalidPrice tests validation for invalid price
func TestCreateOrderInvalidPrice(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	tests := []struct {
		price    float64
		expected string
	}{
		{-10.0, "price cannot be negative"},
		{1000000000.0, "price exceeds maximum allowed value"},
	}

	for _, tt := range tests {
		req := &CreateOrderRequest{
			Product:  "Product",
			Quantity: 1,
			Price:    tt.price,
			Currency: "USD",
		}

		_, err := service.CreateOrder(req)
		if err == nil {
			t.Fatalf("Expected error for price %.2f, got nil", tt.price)
		}

		if err.Error() != tt.expected {
			t.Errorf("For price %.2f: expected '%s', got '%s'", tt.price, tt.expected, err.Error())
		}
	}
}

// TestCreateOrderInvalidCurrency tests validation for invalid currency
func TestCreateOrderInvalidCurrency(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	tests := []struct {
		currency string
		expected string
	}{
		{"", "currency is required"},
		{"AB", "currency must be a 3-character code (e.g., USD, EUR)"},
		{"ABCD", "currency must be a 3-character code (e.g., USD, EUR)"},
		{"XXX", "unsupported currency: XXX"},
	}

	for _, tt := range tests {
		req := &CreateOrderRequest{
			Product:  "Product",
			Quantity: 1,
			Price:    100.0,
			Currency: tt.currency,
		}

		_, err := service.CreateOrder(req)
		if err == nil {
			t.Fatalf("Expected error for currency '%s', got nil", tt.currency)
		}

		if err.Error() != tt.expected {
			t.Errorf("For currency '%s': expected '%s', got '%s'", tt.currency, tt.expected, err.Error())
		}
	}
}

// TestCreateOrderValidCurrencies tests all supported currencies
func TestCreateOrderValidCurrencies(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	currencies := []string{"USD", "EUR", "GBP", "JPY", "AUD", "CAD", "CHF", "INR"}

	for _, currency := range currencies {
		req := &CreateOrderRequest{
			Product:  "Product",
			Quantity: 1,
			Price:    100.0,
			Currency: currency,
		}

		order, err := service.CreateOrder(req)
		if err != nil {
			t.Errorf("Expected no error for currency '%s', got: %v", currency, err)
		}

		if order == nil {
			t.Errorf("Expected order for currency '%s', got nil", currency)
		}
	}
}

// TestGetOrderByID tests retrieving an order by ID
func TestGetOrderByID(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	// Create an order
	req := &CreateOrderRequest{
		Product:  "Laptop",
		Quantity: 1,
		Price:    999.99,
		Currency: "USD",
	}

	created, err := service.CreateOrder(req)
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}

	// Retrieve the order
	retrieved, err := service.GetOrderByID(created.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve order: %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("Expected ID '%s', got '%s'", created.ID, retrieved.ID)
	}

	if retrieved.Product != created.Product {
		t.Errorf("Expected product '%s', got '%s'", created.Product, retrieved.Product)
	}
}

// TestGetOrderByIDNotFound tests retrieving non-existent order
func TestGetOrderByIDNotFound(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	_, err := service.GetOrderByID("ORD-nonexistent")
	if err == nil {
		t.Fatal("Expected error for non-existent order, got nil")
	}
}

// TestGetOrderByIDEmpty tests retrieving with empty ID
func TestGetOrderByIDEmpty(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	_, err := service.GetOrderByID("")
	if err == nil {
		t.Fatal("Expected error for empty order ID, got nil")
	}

	if err.Error() != "order ID cannot be empty" {
		t.Errorf("Expected 'order ID cannot be empty', got '%v'", err)
	}
}

// TestListOrders tests retrieving all orders
func TestListOrders(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	// Create multiple orders
	for i := 0; i < 3; i++ {
		req := &CreateOrderRequest{
			Product:  "Product",
			Quantity: 1,
			Price:    100.0 * float64(i+1),
			Currency: "USD",
		}

		_, err := service.CreateOrder(req)
		if err != nil {
			t.Fatalf("Failed to create order: %v", err)
		}
	}

	// List orders
	orders, err := service.ListOrders()
	if err != nil {
		t.Fatalf("Failed to list orders: %v", err)
	}

	if len(orders) != 3 {
		t.Errorf("Expected 3 orders, got %d", len(orders))
	}
}

// TestListOrdersEmpty tests listing when no orders exist
func TestListOrdersEmpty(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	orders, err := service.ListOrders()
	if err != nil {
		t.Fatalf("Failed to list orders: %v", err)
	}

	if len(orders) != 0 {
		t.Errorf("Expected 0 orders, got %d", len(orders))
	}
}

// TestOrderTotalCalculation tests correct total calculation
func TestOrderTotalCalculation(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	tests := []struct {
		quantity int
		price    float64
		expected float64
	}{
		{1, 10.0, 10.0},
		{2, 15.5, 31.0},
		{5, 99.99, 499.95},
		{100, 0.99, 99.0},
	}

	for _, tt := range tests {
		req := &CreateOrderRequest{
			Product:  "Product",
			Quantity: tt.quantity,
			Price:    tt.price,
			Currency: "USD",
		}

		order, err := service.CreateOrder(req)
		if err != nil {
			t.Fatalf("Failed to create order: %v", err)
		}

		// Allow small floating point differences
		if order.Total < tt.expected-0.01 || order.Total > tt.expected+0.01 {
			t.Errorf("Expected total %.2f, got %.2f", tt.expected, order.Total)
		}
	}
}

// TestOrderIDUniqueness tests that generated IDs are unique
func TestOrderIDUniqueness(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	ids := make(map[string]bool)

	for i := 0; i < 10; i++ {
		req := &CreateOrderRequest{
			Product:  "Product",
			Quantity: 1,
			Price:    100.0,
			Currency: "USD",
		}

		order, err := service.CreateOrder(req)
		if err != nil {
			t.Fatalf("Failed to create order: %v", err)
		}

		if ids[order.ID] {
			t.Errorf("Duplicate order ID generated: %s", order.ID)
		}

		ids[order.ID] = true
	}
}

// TestCreateOrderNilRequest tests handling of nil request
func TestCreateOrderNilRequest(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	_, err := service.CreateOrder(nil)
	if err == nil {
		t.Fatal("Expected error for nil request, got nil")
	}

	if err.Error() != "create order request cannot be nil" {
		t.Errorf("Expected 'create order request cannot be nil', got '%v'", err)
	}
}

// TestCreateOrderProductTooLong tests product name length validation
func TestCreateOrderProductTooLong(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	// Create a product name that's too long
	longProduct := ""
	for i := 0; i < 300; i++ {
		longProduct += "a"
	}

	req := &CreateOrderRequest{
		Product:  longProduct,
		Quantity: 1,
		Price:    100.0,
		Currency: "USD",
	}

	_, err := service.CreateOrder(req)
	if err == nil {
		t.Fatal("Expected error for product name too long, got nil")
	}

	if err.Error() != "product name must not exceed 255 characters" {
		t.Errorf("Expected 'product name must not exceed 255 characters', got '%v'", err)
	}
}

// TestOrderTimestamps tests that timestamps are set
func TestOrderTimestamps(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	req := &CreateOrderRequest{
		Product:  "Product",
		Quantity: 1,
		Price:    100.0,
		Currency: "USD",
	}

	order, err := service.CreateOrder(req)
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}

	if order.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	if order.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}

	if order.UpdatedAt.Before(order.CreatedAt) {
		t.Error("Expected UpdatedAt to be after or equal to CreatedAt")
	}
}

// BenchmarkCreateOrder benchmarks order creation
func BenchmarkCreateOrder(b *testing.B) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	req := &CreateOrderRequest{
		Product:  "Product",
		Quantity: 1,
		Price:    100.0,
		Currency: "USD",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.CreateOrder(req)
	}
}

// BenchmarkGetOrder benchmarks order retrieval
func BenchmarkGetOrder(b *testing.B) {
	repo := repository.NewInMemoryOrderRepository()
	service := NewOrderService(repo)

	req := &CreateOrderRequest{
		Product:  "Product",
		Quantity: 1,
		Price:    100.0,
		Currency: "USD",
	}

	order, _ := service.CreateOrder(req)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.GetOrderByID(order.ID)
	}
}
