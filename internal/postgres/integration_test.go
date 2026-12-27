//go:build integration

package postgres

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/pablopedron/payment-gateway/internal/payment"
)

func TestPostgresRepository(t *testing.T) {
	dsn := os.Getenv("GATEWAY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set GATEWAY_TEST_DATABASE_URL to a disposable local PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	schema := "gateway_test_" + hex.EncodeToString(suffix[:])
	if _, err := tx.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, "SET LOCAL search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../../migrations/001_create_payments.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(tx)
	input := payment.NewRecord{ID: "00000000-0000-4000-8000-000000000001", AmountMinor: 1250, Currency: "EUR", Reference: "synthetic-demo"}
	created, err := repo.Create(ctx, input)
	if err != nil || created.Status != "PENDING" || created.CreatedAt.IsZero() {
		t.Fatalf("create: %+v, %v", created, err)
	}
	found, err := repo.Get(ctx, input.ID)
	if err != nil || found.ID != created.ID || found.AmountMinor != input.AmountMinor || found.Currency != input.Currency || found.Reference != input.Reference || found.Status != created.Status || !found.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("get: %+v, %v", found, err)
	}
	if _, err := repo.Get(ctx, "00000000-0000-4000-8000-000000000002"); !errors.Is(err, payment.ErrNotFound) {
		t.Fatalf("missing payment: %v", err)
	}
	input.ID = "00000000-0000-4000-8000-000000000003"
	input.AmountMinor = 0
	if _, err := repo.Create(ctx, input); err == nil {
		t.Fatal("database accepted zero amount")
	}
}
