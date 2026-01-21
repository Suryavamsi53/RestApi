package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/suryavamsivaggu/restapi/internal/service"
	"github.com/suryavamsivaggu/restapi/pkg/logger"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	orderService *service.OrderService
}

// NewHandler creates a new handler with dependencies
func NewHandler(orderService *service.OrderService) *Handler {
	return &Handler{
		orderService: orderService,
	}
}

// CreateOrderRequest represents the incoming create order request
type CreateOrderRequest struct {
	Product  string  `json:"product"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
	Currency string  `json:"currency"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
}

// CreateOrder handles POST /api/orders
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if r.Method != http.MethodPost {
		logger.GetLogger().WarnWithContext(ctx, "invalid_method", "method", r.Method)
		writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.GetLogger().ErrorWithContext(ctx, "failed_to_decode_request_body", err)
		writeErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	logger.GetLogger().InfoWithContext(ctx, "order_creation_started",
		"product", req.Product,
		"quantity", req.Quantity,
		"price", req.Price,
		"currency", req.Currency,
	)

	// Convert to service request
	serviceReq := &service.CreateOrderRequest{
		Product:  req.Product,
		Quantity: req.Quantity,
		Price:    req.Price,
		Currency: req.Currency,
	}

	// Call service
	order, err := h.orderService.CreateOrder(serviceReq)
	if err != nil {
		logger.GetLogger().ErrorWithContext(ctx, "order_creation_failed", err)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	// Add order ID to context for subsequent logs
	ctx = logger.GetLogger().WithOrderID(ctx, order.ID)
	logger.GetLogger().InfoWithContext(ctx, "order_created_successfully")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(SuccessResponse{Success: true, Data: order})
}

// GetOrder handles GET /api/orders/{id}
func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract ID from URL path
	orderID := strings.TrimPrefix(r.URL.Path, "/api/orders/")
	if orderID == "" || orderID == "/api/orders" {
		writeErrorResponse(w, http.StatusBadRequest, "Order ID is required")
		return
	}

	order, err := h.orderService.GetOrderByID(orderID)
	if err != nil {
		// Check if it's a not found error
		if strings.Contains(err.Error(), "not found") {
			writeErrorResponse(w, http.StatusNotFound, "Order not found")
		} else {
			writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(SuccessResponse{Success: true, Data: order})
}

// ListOrders handles GET /api/orders
func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	orders, err := h.orderService.ListOrders()
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return empty array instead of nil for consistency
	if orders == nil {
		orders = make([]*service.Order, 0)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(SuccessResponse{Success: true, Data: orders})
}

// writeErrorResponse writes a JSON error response
func writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
	})
}
