package contextWrapper

import (
	"context"
)

// WithCorrelationId
// Function wraps a context with a correlation id
func WithCorrelationId(ctx context.Context, correlationId string) context.Context {
	return context.WithValue(ctx, "correlation-id", correlationId)
}
