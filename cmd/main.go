package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/suryavamsivaggu/restapi/internal/handler"
	"github.com/suryavamsivaggu/restapi/internal/middleware"
	"github.com/suryavamsivaggu/restapi/internal/repository"
	"github.com/suryavamsivaggu/restapi/internal/service"
	"github.com/suryavamsivaggu/restapi/internal/worker"
	"github.com/suryavamsivaggu/restapi/pkg/events"
)

func main() {
	// Initialize event bus
	eventBus := events.NewEventBus()

	// Initialize repository, service, and handler layers
	orderRepo := repository.NewInMemoryOrderRepository()
	orderService := service.NewOrderServiceWithEventBus(orderRepo, eventBus)
	orderHandler := handler.NewHandler(orderService)

	// Initialize and start background worker
	orderWorker := worker.NewOrderWorker(eventBus)
	orderWorker.Start()

	// Create a simple HTTP server
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("GET /health", healthHandler)

	// API endpoints
	mux.HandleFunc("GET /", homeHandler)

	// Order API routes
	mux.HandleFunc("POST /api/orders", orderHandler.CreateOrder)
	mux.HandleFunc("GET /api/orders/", orderHandler.GetOrder)
	mux.HandleFunc("GET /api/orders", orderHandler.ListOrders)

	// 404 handler - catch all unmatched routes
	mux.HandleFunc("/", notFoundHandler)

	// Apply middleware chain to the router
	handler := middleware.ChainMiddleware(
		mux,
		middleware.RecoveryMiddleware,
		middleware.CORSMiddleware,
		middleware.ContentTypeMiddleware,
		middleware.LoggingMiddleware,
		middleware.RequestIDMiddleware,
	)

	// Create HTTP server
	port := ":8080"
	server := &http.Server{
		Addr:              port,
		Handler:           handler,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
	}

	// Channel to listen for errors from the server
	serverErrors := make(chan error, 1)

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on http://localhost%s\n", port)
		serverErrors <- server.ListenAndServe()
	}()

	// Channel to listen for OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Wait for shutdown signal or server error
	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	case sig := <-sigChan:
		log.Printf("Received signal: %v", sig)
		gracefulShutdown(server, orderWorker)
	}
}

// gracefulShutdown performs graceful shutdown of the HTTP server and background workers
func gracefulShutdown(server *http.Server, orderWorker *worker.OrderWorker) {
	// Create a context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("Initiating graceful shutdown...")

	// Stop background worker first
	orderWorker.Stop()

	// Attempt graceful shutdown of HTTP server
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Graceful shutdown error: %v, forcing shutdown", err)
		if err := server.Close(); err != nil {
			log.Fatalf("Server forced close error: %v", err)
		}
	} else {
		log.Println("Server gracefully shut down")
	}
}

// healthHandler handles health check requests
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"healthy","timestamp":"%s"}`, time.Now().Format(time.RFC3339))
}

// homeHandler handles the root path
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"message":"Welcome to REST API","version":"1.0.0","endpoints":{"/health":"Health check"}}`)
}

// notFoundHandler handles 404 responses
func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprintf(w, `{"error":"404 - Not Found","path":"%s","method":"%s"}`, r.URL.Path, r.Method)
}
