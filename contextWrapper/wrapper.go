package contextWrapper

import (
	"context"
	"github.com/google/uuid"
)

// CorrelationId
// a function wraps a given context with correlation-id, if not exist before starting the process
func CorrelationId(ctx context.Context) context.Context {

	return context.WithValue(ctx, "correlation-id", uuid.New().String())
}

func WithCorrelationId(ctx context.Context, correlationId string) context.Context {
	return context.WithValue(ctx, "correlation-id", correlationId)
}
