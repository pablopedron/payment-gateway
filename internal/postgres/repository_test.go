package postgres

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/pablopedron/payment-gateway/internal/payment"
)

// stubDriver records SQL and arguments without a PostgreSQL server.
type stubDriver struct {
	query string
	args  []driver.NamedValue
	row   []driver.Value
	err   error
}

func (s *stubDriver) Connect(context.Context) (driver.Conn, error) { return s, nil }
func (s *stubDriver) Driver() driver.Driver                        { return s }
func (s *stubDriver) Open(string) (driver.Conn, error)             { return s, nil }
func (s *stubDriver) Close() error                                 { return nil }
func (s *stubDriver) Begin() (driver.Tx, error)                    { return nil, errors.New("unexpected transaction") }
func (s *stubDriver) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}
func (s *stubDriver) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	s.query, s.args = query, args
	if s.err != nil {
		return nil, s.err
	}
	return &stubRows{row: s.row}, nil
}

type stubRows struct{ row []driver.Value }

func (*stubRows) Columns() []string { return strings.Split(columns, ", ") }
func (*stubRows) Close() error      { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if r.row == nil {
		return io.EOF
	}
	copy(dest, r.row)
	r.row = nil
	return nil
}

func testRepository(t *testing.T, stub *stubDriver) *Repository {
	t.Helper()
	db := sql.OpenDB(stub)
	t.Cleanup(func() { _ = db.Close() })
	return NewRepository(db)
}

func TestCreate(t *testing.T) {
	input := payment.NewRecord{ID: "00000000-0000-4000-8000-000000000001", AmountMinor: 1250, Currency: "EUR", Reference: "demo ' reference"}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	stub := &stubDriver{row: []driver.Value{input.ID, input.AmountMinor, input.Currency, input.Reference, "PENDING", now}}
	record, err := testRepository(t, stub).Create(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	want := payment.Record{ID: input.ID, AmountMinor: input.AmountMinor, Currency: input.Currency, Reference: input.Reference, Status: "PENDING", CreatedAt: now}
	if record != want {
		t.Fatalf("record = %+v, want %+v", record, want)
	}
	args := []driver.NamedValue{{Ordinal: 1, Value: input.ID}, {Ordinal: 2, Value: input.AmountMinor}, {Ordinal: 3, Value: input.Currency}, {Ordinal: 4, Value: input.Reference}}
	if !reflect.DeepEqual(stub.args, args) || !strings.Contains(stub.query, "VALUES ($1, $2, $3, $4)") || strings.Contains(stub.query, input.Reference) {
		t.Fatalf("expected parameterized insert, got %q with %v", stub.query, stub.args)
	}
}

func TestGetNotFound(t *testing.T) {
	stub := &stubDriver{}
	_, err := testRepository(t, stub).Get(context.Background(), "missing")
	if !errors.Is(err, payment.ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
	if !strings.Contains(stub.query, "WHERE id = $1") || len(stub.args) != 1 || stub.args[0].Value != "missing" {
		t.Fatal("expected parameterized lookup")
	}
}

func TestDatabaseError(t *testing.T) {
	failure := errors.New("database unavailable")
	repo := testRepository(t, &stubDriver{err: failure})
	if _, err := repo.Get(context.Background(), "id"); !errors.Is(err, failure) {
		t.Fatalf("get error = %v", err)
	}
	if _, err := repo.Create(context.Background(), payment.NewRecord{}); !errors.Is(err, failure) {
		t.Fatalf("create error = %v", err)
	}
}

func TestCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	stub := &stubDriver{}
	_, err := testRepository(t, stub).Get(ctx, "id")
	if !errors.Is(err, context.Canceled) || stub.query != "" {
		t.Fatalf("error = %v, query = %q", err, stub.query)
	}
}
