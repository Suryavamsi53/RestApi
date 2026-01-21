package repository

import (
	"sync"
	"testing"
	"time"

	"github.com/suryavamsivaggu/restapi/internal/model"
)

// TestCreateOrder tests creating an order in the repository
func TestCreateOrder(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	order := &model.Order{
		ID:        "ORD-001",
		Product:   "Laptop",
		Quantity:  1,
		Price:     999.99,
		Total:     999.99,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := repo.CreateOrder(order)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify the order was stored
	stored, err := repo.GetOrderByID("ORD-001")
	if err != nil {
		t.Fatalf("Failed to retrieve order: %v", err)
	}

	if stored.ID != order.ID {
		t.Errorf("Expected ID '%s', got '%s'", order.ID, stored.ID)
	}
}

// TestCreateOrderNil tests creating a nil order
func TestCreateOrderNil(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	err := repo.CreateOrder(nil)
	if err == nil {
		t.Fatal("Expected error for nil order, got nil")
	}

	if err.Error() != "order cannot be nil" {
		t.Errorf("Expected 'order cannot be nil', got '%v'", err)
	}
}

// TestCreateOrderEmptyID tests creating an order with empty ID
func TestCreateOrderEmptyID(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	order := &model.Order{
		ID:        "",
		Product:   "Laptop",
		Quantity:  1,
		Price:     999.99,
		Total:     999.99,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := repo.CreateOrder(order)
	if err == nil {
		t.Fatal("Expected error for empty ID, got nil")
	}

	if err.Error() != "order ID is required" {
		t.Errorf("Expected 'order ID is required', got '%v'", err)
	}
}

// TestCreateOrderDuplicate tests creating a duplicate order
func TestCreateOrderDuplicate(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	order := &model.Order{
		ID:        "ORD-001",
		Product:   "Laptop",
		Quantity:  1,
		Price:     999.99,
		Total:     999.99,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := repo.CreateOrder(order)
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}

	// Try to create duplicate
	err = repo.CreateOrder(order)
	if err == nil {
		t.Fatal("Expected error for duplicate order, got nil")
	}

	if err.Error() != "order with this ID already exists" {
		t.Errorf("Expected 'order with this ID already exists', got '%v'", err)
	}
}

// TestGetOrderByID tests retrieving an order by ID
func TestGetOrderByID(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	order := &model.Order{
		ID:        "ORD-001",
		Product:   "Laptop",
		Quantity:  1,
		Price:     999.99,
		Total:     999.99,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	repo.CreateOrder(order)

	retrieved, err := repo.GetOrderByID("ORD-001")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if retrieved.Product != "Laptop" {
		t.Errorf("Expected product 'Laptop', got '%s'", retrieved.Product)
	}
}

// TestGetOrderByIDNotFound tests retrieving non-existent order
func TestGetOrderByIDNotFound(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	_, err := repo.GetOrderByID("ORD-nonexistent")
	if err == nil {
		t.Fatal("Expected error for non-existent order, got nil")
	}

	if err.Error() != "order not found" {
		t.Errorf("Expected 'order not found', got '%v'", err)
	}
}

// TestGetOrderByIDEmpty tests retrieving with empty ID
func TestGetOrderByIDEmpty(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	_, err := repo.GetOrderByID("")
	if err == nil {
		t.Fatal("Expected error for empty ID, got nil")
	}

	if err.Error() != "order ID is required" {
		t.Errorf("Expected 'order ID is required', got '%v'", err)
	}
}

// TestListOrders tests listing all orders
func TestListOrders(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	// Create multiple orders
	for i := 1; i <= 3; i++ {
		order := &model.Order{
			ID:        "ORD-00" + string(rune('0'+i)),
			Product:   "Product",
			Quantity:  i,
			Price:     100.0 * float64(i),
			Total:     100.0 * float64(i*i),
			Status:    "pending",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		repo.CreateOrder(order)
	}

	orders, err := repo.ListOrders()
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(orders) != 3 {
		t.Errorf("Expected 3 orders, got %d", len(orders))
	}
}

// TestListOrdersEmpty tests listing when no orders exist
func TestListOrdersEmpty(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	orders, err := repo.ListOrders()
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(orders) != 0 {
		t.Errorf("Expected 0 orders, got %d", len(orders))
	}
}

// TestThreadSafety tests concurrent access to repository
func TestThreadSafety(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	var wg sync.WaitGroup
	errorChan := make(chan error, 10)

	// Create orders concurrently
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			order := &model.Order{
				ID:        "ORD-" + formatID(id),
				Product:   "Product",
				Quantity:  1,
				Price:     100.0,
				Total:     100.0,
				Status:    "pending",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			if err := repo.CreateOrder(order); err != nil {
				errorChan <- err
			}
		}(i)
	}

	wg.Wait() // Wait for all creates to complete

	// Retrieve orders concurrently
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			_, err := repo.GetOrderByID("ORD-" + formatID(id))
			if err != nil {
				errorChan <- err
			}
		}(i)
	}

	wg.Wait()
	close(errorChan)

	// Check for errors
	for err := range errorChan {
		if err != nil {
			t.Errorf("Concurrent operation error: %v", err)
		}
	}
}

// TestOrderDefensiveCopy tests that returned orders are copies
func TestOrderDefensiveCopy(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	order := &model.Order{
		ID:        "ORD-001",
		Product:   "Laptop",
		Quantity:  1,
		Price:     999.99,
		Total:     999.99,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	repo.CreateOrder(order)

	retrieved, _ := repo.GetOrderByID("ORD-001")

	// Modify the retrieved order
	retrieved.Product = "Modified"

	// Get the order again
	retrieved2, _ := repo.GetOrderByID("ORD-001")

	// Original should not be modified
	if retrieved2.Product != "Laptop" {
		t.Error("Expected defensive copy, but original was modified")
	}
}

// BenchmarkCreateOrder benchmarks order creation
func BenchmarkCreateOrder(b *testing.B) {
	repo := NewInMemoryOrderRepository()

	order := &model.Order{
		ID:        "ORD-001",
		Product:   "Product",
		Quantity:  1,
		Price:     100.0,
		Total:     100.0,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Create new order with unique ID each time
		o := *order
		o.ID = "ORD-" + string(rune('0'+(i%10)))
		repo.CreateOrder(&o)
	}
}

// BenchmarkGetOrder benchmarks order retrieval
func BenchmarkGetOrder(b *testing.B) {
	repo := NewInMemoryOrderRepository()

	order := &model.Order{
		ID:        "ORD-001",
		Product:   "Product",
		Quantity:  1,
		Price:     100.0,
		Total:     100.0,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	repo.CreateOrder(order)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.GetOrderByID("ORD-001")
	}
}

// BenchmarkListOrders benchmarks listing orders
func BenchmarkListOrders(b *testing.B) {
	repo := NewInMemoryOrderRepository()

	// Create 100 orders
	for i := 0; i < 100; i++ {
		order := &model.Order{
			ID:        "ORD-" + string(rune('0'+(i%10))),
			Product:   "Product",
			Quantity:  1,
			Price:     100.0,
			Total:     100.0,
			Status:    "pending",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		repo.CreateOrder(order)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.ListOrders()
	}
}

// formatID formats an integer ID with leading zero
func formatID(id int) string {
	if id < 10 {
		return "0" + string(rune('0'+id))
	}
	return string(rune('0'+(id/10))) + string(rune('0'+(id%10)))
}
