package logger

import (
	"context"
	"log/slog"
	"os"
)

// Logger wraps slog.Logger for consistent logging
type Logger struct {
	*slog.Logger
}

// RequestIDKey is the context key for request ID
type RequestIDKey string

const RequestID RequestIDKey = "request_id"

// OrderIDKey is the context key for order ID
type OrderIDKey string

const OrderID OrderIDKey = "order_id"

// NewLogger creates a new structured logger
func NewLogger() *Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Customize attribute names if needed
			return a
		},
	}

	handler := slog.NewJSONHandler(os.Stdout, opts)
	return &Logger{
		Logger: slog.New(handler),
	}
}

// WithRequestID returns a logger with request ID context
func (l *Logger) WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestID, requestID)
}

// WithOrderID returns a logger with order ID context
func (l *Logger) WithOrderID(ctx context.Context, orderID string) context.Context {
	return context.WithValue(ctx, OrderID, orderID)
}

// InfoWithContext logs an info message with context
func (l *Logger) InfoWithContext(ctx context.Context, msg string, args ...interface{}) {
	attrs := extractContextAttrs(ctx)
	l.Logger.InfoContext(ctx, msg, append([]interface{}{}, attrs...)...)
}

// ErrorWithContext logs an error message with context
func (l *Logger) ErrorWithContext(ctx context.Context, msg string, err error, args ...interface{}) {
	attrs := []interface{}{"error", err.Error()}
	contextAttrs := extractContextAttrs(ctx)
	attrs = append(attrs, contextAttrs...)
	l.Logger.ErrorContext(ctx, msg, append(attrs, args...)...)
}

// WarnWithContext logs a warning message with context
func (l *Logger) WarnWithContext(ctx context.Context, msg string, args ...interface{}) {
	attrs := extractContextAttrs(ctx)
	l.Logger.WarnContext(ctx, msg, append([]interface{}{}, attrs...)...)
}

// DebugWithContext logs a debug message with context
func (l *Logger) DebugWithContext(ctx context.Context, msg string, args ...interface{}) {
	attrs := extractContextAttrs(ctx)
	l.Logger.DebugContext(ctx, msg, append([]interface{}{}, attrs...)...)
}

// extractContextAttrs extracts request ID and order ID from context
func extractContextAttrs(ctx context.Context) []interface{} {
	var attrs []interface{}

	if requestID, ok := ctx.Value(RequestID).(string); ok && requestID != "" {
		attrs = append(attrs, "request_id", requestID)
	}

	if orderID, ok := ctx.Value(OrderID).(string); ok && orderID != "" {
		attrs = append(attrs, "order_id", orderID)
	}

	return attrs
}

// Global logger instance
var globalLogger *Logger

// init initializes the global logger
func init() {
	globalLogger = NewLogger()
}

// GetLogger returns the global logger instance
func GetLogger() *Logger {
	return globalLogger
}
