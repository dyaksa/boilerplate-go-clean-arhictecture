package pqsql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/lib/pq"
)

var _ TxCollection = &txDatabase{}

type Collection interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) (*sql.Row, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) (*sql.Row, error)
	Exec(query string, args ...any) (sql.Result, error)
}

type database struct {
	db *sql.DB
}

func (d *database) Exec(query string, args ...any) (sql.Result, error) {
	return d.db.Exec(query, args...)
}

func (d *database) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return d.db.ExecContext(ctx, query, args...)
}

func (d *database) Query(query string, args ...any) (*sql.Rows, error) {
	return d.db.Query(query, args...)
}

func (d *database) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return d.db.QueryContext(ctx, query, args...)
}

func (d *database) QueryRow(query string, args ...any) (*sql.Row, error) {
	row := d.db.QueryRow(query, args...)
	switch {
	case errors.Is(row.Err(), sql.ErrNoRows):
		return nil, fmt.Errorf("record database not found")
	case row.Err() != nil:
		return nil, row.Err()
	default:
		return row, nil
	}
}

func (d *database) QueryRowContext(ctx context.Context, query string, args ...any) (*sql.Row, error) {
	row := d.db.QueryRowContext(ctx, query, args...)
	switch {
	case errors.Is(row.Err(), sql.ErrNoRows):
		return nil, fmt.Errorf("record not found")
	case row.Err() != nil:
		return nil, row.Err()
	default:
		return row, nil
	}
}

type TxCollection interface {
	QueryContext(ctx context.Context, tx *sql.Tx, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, tx *sql.Tx, query string, args ...any) (*sql.Row, error)
	ExecContext(ctx context.Context, tx *sql.Tx, query string, args ...any) error
	Query(tx *sql.Tx, query string, args ...any) (*sql.Rows, error)
	QueryRow(tx *sql.Tx, query string, args ...any) (*sql.Row, error)
	Exec(tx *sql.Tx, query string, args ...any) error
}

type txDatabase struct {
}

func (d *txDatabase) ExecContext(ctx context.Context, tx *sql.Tx, query string, args ...any) error {
	_, err := tx.ExecContext(ctx, query, args...)
	return err
}

func (d *txDatabase) QueryContext(ctx context.Context, tx *sql.Tx, query string, args ...any) (*sql.Rows, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (d *txDatabase) QueryRowContext(ctx context.Context, tx *sql.Tx, query string, args ...any) (*sql.Row, error) {
	row := tx.QueryRowContext(ctx, query, args...)
	switch {
	case errors.Is(row.Err(), sql.ErrNoRows):
		return nil, fmt.Errorf("no rows found")
	case row.Err() != nil:
		return nil, row.Err()
	default:
		return row, nil
	}

}

func (d *txDatabase) Exec(tx *sql.Tx, query string, args ...any) error {
	_, err := tx.Exec(query, args...)
	return err
}

func (d *txDatabase) Query(tx *sql.Tx, query string, args ...any) (*sql.Rows, error) {
	rows, err := tx.Query(query, args...)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (d *txDatabase) QueryRow(tx *sql.Tx, query string, args ...any) (*sql.Row, error) {
	row := tx.QueryRow(query, args...)
	switch {
	case errors.Is(row.Err(), sql.ErrNoRows):
		return nil, fmt.Errorf("no rows found")
	case row.Err() != nil:
		return nil, row.Err()
	default:
		return row, nil
	}
}

type Client interface {
	TxDatabase() TxCollection
	Database() Collection
	Connect(ctx context.Context) error
	Disconnect() error
	Transaction(ctx context.Context, fn func(ctx context.Context, tx *sql.Tx) (any, error)) (any, error)
	Ping(ctx context.Context) error
}

type postgresClient struct {
	db *sql.DB
	WrapperTx
}

func (c *postgresClient) TxDatabase() TxCollection {
	return &txDatabase{}
}

func (c *postgresClient) Database() Collection {
	return &database{db: c.db}
}

func (c *postgresClient) Ping(ctx context.Context) error {
	return c.db.PingContext(ctx)
}

func (c *postgresClient) Disconnect() error {
	return c.db.Close()
}

func (c *postgresClient) Connect(ctx context.Context) error {
	if _, err := c.db.Conn(ctx); err != nil {
		return err
	}
	return nil
}

func (c *postgresClient) Transaction(ctx context.Context, fn func(ctx context.Context, tx *sql.Tx) (any, error)) (any, error) {
	return c.WrapperTx.WrapTx(ctx, fn)
}

func NewClient(connection string) (Client, error) {
	db, err := sql.Open("postgres", connection)
	if err != nil {
		return nil, err
	}

	return &postgresClient{db: db}, nil
}
