package payment

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("payment not found")

// Record is the stored representation of a simulated payment.
type Record struct {
	ID          string
	AmountMinor int64
	Currency    string
	Reference   string
	Status      string
	CreatedAt   time.Time
}

type NewRecord struct {
	ID          string
	AmountMinor int64
	Currency    string
	Reference   string
}

type Repository interface {
	Create(ctx context.Context, input NewRecord) (Record, error)
	Get(ctx context.Context, id string) (Record, error)
}
