package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/suryavamsivaggu/restapi/internal/repository"
	"github.com/suryavamsivaggu/restapi/internal/service"
)

// TestCreateOrderHandler tests POST /api/orders
func TestCreateOrderHandler(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	svc := service.NewOrderService(repo)
	handler := NewHandler(svc)

	body := CreateOrderRequest{
		Product:  "Laptop",
		Quantity: 1,
		Price:    999.99,
		Currency: "USD",
	}

	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/orders", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handler.CreateOrder(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var response SuccessResponse
	json.NewDecoder(w.Body).Decode(&response)

	if !response.Success {
		t.Error("Expected success to be true")
	}
}

// TestCreateOrderHandlerInvalidMethod tests invalid method
func TestCreateOrderHandlerInvalidMethod(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	svc := service.NewOrderService(repo)
	handler := NewHandler(svc)

	req := httptest.NewRequest("GET", "/api/orders", nil)
	w := httptest.NewRecorder()
	handler.CreateOrder(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

// TestCreateOrderHandlerInvalidBody tests invalid JSON
func TestCreateOrderHandlerInvalidBody(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	svc := service.NewOrderService(repo)
	handler := NewHandler(svc)

	req := httptest.NewRequest("POST", "/api/orders", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handler.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

// TestCreateOrderHandlerValidationError tests validation error
func TestCreateOrderHandlerValidationError(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	svc := service.NewOrderService(repo)
	handler := NewHandler(svc)

	body := CreateOrderRequest{
		Product:  "Laptop",
		Quantity: -1,
		Price:    999.99,
		Currency: "USD",
	}

	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/orders", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handler.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var errorResponse ErrorResponse
	json.NewDecoder(w.Body).Decode(&errorResponse)

	if errorResponse.Error != "Bad Request" {
		t.Errorf("Expected error 'Bad Request', got '%s'", errorResponse.Error)
	}
}

// TestGetOrderHandler tests GET /api/orders/{id}
func TestGetOrderHandler(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	svc := service.NewOrderService(repo)
	handler := NewHandler(svc)

	// Create an order first
	createReq := &service.CreateOrderRequest{
		Product:  "Laptop",
		Quantity: 1,
		Price:    999.99,
		Currency: "USD",
	}

	order, _ := svc.CreateOrder(createReq)

	// Get the order
	req := httptest.NewRequest("GET", "/api/orders/"+order.ID, nil)
	w := httptest.NewRecorder()
	handler.GetOrder(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response SuccessResponse
	json.NewDecoder(w.Body).Decode(&response)

	if !response.Success {
		t.Error("Expected success to be true")
	}
}

// TestGetOrderHandlerNotFound tests 404 response
func TestGetOrderHandlerNotFound(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	svc := service.NewOrderService(repo)
	handler := NewHandler(svc)

	req := httptest.NewRequest("GET", "/api/orders/ORD-nonexistent", nil)
	w := httptest.NewRecorder()
	handler.GetOrder(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

// TestListOrdersHandler tests GET /api/orders
func TestListOrdersHandler(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	svc := service.NewOrderService(repo)
	handler := NewHandler(svc)

	// Create multiple orders
	for i := 0; i < 3; i++ {
		createReq := &service.CreateOrderRequest{
			Product:  "Product",
			Quantity: 1,
			Price:    100.0 * float64(i+1),
			Currency: "USD",
		}

		svc.CreateOrder(createReq)
	}

	// List orders
	req := httptest.NewRequest("GET", "/api/orders", nil)
	w := httptest.NewRecorder()
	handler.ListOrders(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response SuccessResponse
	json.NewDecoder(w.Body).Decode(&response)

	if !response.Success {
		t.Error("Expected success to be true")
	}
}

// TestListOrdersHandlerEmpty tests listing empty orders
func TestListOrdersHandlerEmpty(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	svc := service.NewOrderService(repo)
	handler := NewHandler(svc)

	req := httptest.NewRequest("GET", "/api/orders", nil)
	w := httptest.NewRecorder()
	handler.ListOrders(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response SuccessResponse
	json.NewDecoder(w.Body).Decode(&response)

	if !response.Success {
		t.Error("Expected success to be true")
	}
}

// TestCreateOrderHandlerContentType tests Content-Type header
func TestCreateOrderHandlerContentType(t *testing.T) {
	repo := repository.NewInMemoryOrderRepository()
	svc := service.NewOrderService(repo)
	handler := NewHandler(svc)

	body := CreateOrderRequest{
		Product:  "Laptop",
		Quantity: 1,
		Price:    999.99,
		Currency: "USD",
	}

	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/orders", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handler.CreateOrder(w, req)

	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", w.Header().Get("Content-Type"))
	}
}
