package worker

import (
	"context"
	"sync"
	"time"

	"github.com/suryavamsivaggu/restapi/pkg/events"
	"github.com/suryavamsivaggu/restapi/pkg/logger"
)

// OrderWorker processes order events
type OrderWorker struct {
	eventBus  *events.EventBus
	eventChan chan events.Event
	done      chan struct{}
	wg        sync.WaitGroup
}

// NewOrderWorker creates a new order worker
func NewOrderWorker(eventBus *events.EventBus) *OrderWorker {
	return &OrderWorker{
		eventBus:  eventBus,
		eventChan: eventBus.Subscribe(events.OrderCreatedEvent, 100),
		done:      make(chan struct{}),
	}
}

// Start starts the worker to process events
func (w *OrderWorker) Start() {
	w.wg.Add(1)
	go w.processEvents()
	logger.GetLogger().InfoWithContext(context.Background(), "order_worker_started")
}

// processEvents processes incoming events
func (w *OrderWorker) processEvents() {
	defer w.wg.Done()

	for {
		select {
		case <-w.done:
			logger.GetLogger().InfoWithContext(context.Background(), "order_worker_shutting_down")
			return
		case event, ok := <-w.eventChan:
			if !ok {
				return
			}
			w.handleEvent(event)
		}
	}
}

// handleEvent handles a specific event
func (w *OrderWorker) handleEvent(event events.Event) {
	// Add a small delay to simulate async processing
	time.Sleep(100 * time.Millisecond)

	switch event.Type {
	case events.OrderCreatedEvent:
		w.handleOrderCreated(event)
	case events.OrderUpdatedEvent:
		w.handleOrderUpdated(event)
	case events.OrderDeletedEvent:
		w.handleOrderDeleted(event)
	default:
		logger.GetLogger().WarnWithContext(context.Background(), "unknown_event_type",
			"event_type", event.Type,
		)
	}
}

// handleOrderCreated handles order created events
func (w *OrderWorker) handleOrderCreated(event events.Event) {
	data, ok := event.Data.(events.OrderEventData)
	if !ok {
		logger.GetLogger().ErrorWithContext(context.Background(), "invalid_event_data_for_order_created",
			nil,
		)
		return
	}

	ctx := logger.GetLogger().WithOrderID(context.Background(), data.Order.ID)

	if data.Error != nil {
		logger.GetLogger().ErrorWithContext(ctx, "order_creation_event_with_error", data.Error)
		return
	}

	logger.GetLogger().InfoWithContext(ctx, "order_created_event_processed",
		"product", data.Order.Product,
		"quantity", data.Order.Quantity,
		"price", data.Order.Price,
		"total", data.Order.Total,
	)

	// Simulate additional processing tasks
	// - Send confirmation email
	// - Update inventory
	// - Create audit log
	// - Trigger notifications
	w.simulateProcessing(data.Order.ID)
}

// handleOrderUpdated handles order updated events
func (w *OrderWorker) handleOrderUpdated(event events.Event) {
	data, ok := event.Data.(events.OrderEventData)
	if !ok {
		logger.GetLogger().ErrorWithContext(context.Background(), "invalid_event_data_for_order_updated",
			nil,
		)
		return
	}

	ctx := logger.GetLogger().WithOrderID(context.Background(), data.Order.ID)
	logger.GetLogger().InfoWithContext(ctx, "order_updated_event_processed",
		"status", data.Order.Status,
	)
}

// handleOrderDeleted handles order deleted events
func (w *OrderWorker) handleOrderDeleted(event events.Event) {
	data, ok := event.Data.(events.OrderEventData)
	if !ok {
		logger.GetLogger().ErrorWithContext(context.Background(), "invalid_event_data_for_order_deleted",
			nil,
		)
		return
	}

	ctx := logger.GetLogger().WithOrderID(context.Background(), data.Order.ID)
	logger.GetLogger().InfoWithContext(ctx, "order_deleted_event_processed")
}

// simulateProcessing simulates additional background processing
func (w *OrderWorker) simulateProcessing(orderID string) {
	ctx := logger.GetLogger().WithOrderID(context.Background(), orderID)

	logger.GetLogger().InfoWithContext(ctx, "processing_task_started", "task", "send_confirmation_email")
	time.Sleep(200 * time.Millisecond)

	logger.GetLogger().InfoWithContext(ctx, "processing_task_started", "task", "update_inventory")
	time.Sleep(200 * time.Millisecond)

	logger.GetLogger().InfoWithContext(ctx, "processing_task_started", "task", "create_audit_log")
	time.Sleep(100 * time.Millisecond)

	logger.GetLogger().InfoWithContext(ctx, "order_processing_completed_successfully")
}

// Stop gracefully stops the worker
func (w *OrderWorker) Stop() {
	logger.GetLogger().InfoWithContext(context.Background(), "stopping_order_worker")
	close(w.done)
	w.wg.Wait()
	logger.GetLogger().InfoWithContext(context.Background(), "order_worker_stopped")
}

// IsRunning checks if the worker is running
func (w *OrderWorker) IsRunning() bool {
	select {
	case <-w.done:
		return false
	default:
		return true
	}
}
