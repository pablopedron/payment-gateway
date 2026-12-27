package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/pablopedron/payment-gateway/internal/payment"
)

// Querier allows the repository to use a connection pool or a transaction.
type Querier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type Repository struct {
	db Querier
}

var _ payment.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{db: db}
}

const columns = "id, amount_minor, currency, reference, status, created_at"

func (r *Repository) Create(ctx context.Context, input payment.NewRecord) (payment.Record, error) {
	row := r.db.QueryRowContext(ctx, `INSERT INTO payments (id, amount_minor, currency, reference)
VALUES ($1, $2, $3, $4) RETURNING `+columns,
		input.ID, input.AmountMinor, input.Currency, input.Reference)
	record, err := scan(row)
	if err != nil {
		return payment.Record{}, fmt.Errorf("create payment: %w", err)
	}
	return record, nil
}

func (r *Repository) Get(ctx context.Context, id string) (payment.Record, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+columns+` FROM payments WHERE id = $1`, id)
	record, err := scan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return payment.Record{}, payment.ErrNotFound
	}
	if err != nil {
		return payment.Record{}, fmt.Errorf("get payment: %w", err)
	}
	return record, nil
}

func scan(row *sql.Row) (payment.Record, error) {
	var record payment.Record
	err := row.Scan(&record.ID, &record.AmountMinor, &record.Currency,
		&record.Reference, &record.Status, &record.CreatedAt)
	return record, err
}
