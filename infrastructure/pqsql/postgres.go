package pqsql

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

var _ Collection = &Database{}

type Collection interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
}

type Database struct {
	db *sql.DB
}

func (d *Database) Exec(query string, args ...any) (sql.Result, error) {
	return d.db.Exec(query, args...)
}

func (d *Database) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return d.db.ExecContext(ctx, query, args...)
}

func (d *Database) Query(query string, args ...any) (*sql.Rows, error) {
	return d.db.Query(query, args...)
}

func (d *Database) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return d.db.QueryContext(ctx, query, args...)
}

func (d *Database) QueryRow(query string, args ...any) *sql.Row {
	return d.db.QueryRow(query, args...)
}

func (d *Database) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return d.db.QueryRowContext(ctx, query, args...)
}

var _ TxCollection = &TxDatabase{}

type TxCollection interface {
	TxQueryContext(ctx context.Context, tx *sql.Tx, query string, args ...any) (*sql.Rows, error)
	TxQueryRowContext(ctx context.Context, tx *sql.Tx, query string, args ...any) *sql.Row
	TxExecContext(ctx context.Context, tx *sql.Tx, query string, args ...any) error
	TxQuery(tx *sql.Tx, query string, args ...any) (*sql.Rows, error)
	TxQueryRow(tx *sql.Tx, query string, args ...any) *sql.Row
	TxExec(tx *sql.Tx, query string, args ...any) error
}

type TxDatabase struct{}

func (d *TxDatabase) TxExecContext(ctx context.Context, tx *sql.Tx, query string, args ...any) error {
	_, err := tx.ExecContext(ctx, query, args...)
	return err
}

func (d *TxDatabase) TxQueryContext(ctx context.Context, tx *sql.Tx, query string, args ...any) (*sql.Rows, error) {
	return tx.QueryContext(ctx, query, args...)
}

func (d *TxDatabase) TxQueryRowContext(ctx context.Context, tx *sql.Tx, query string, args ...any) *sql.Row {
	return tx.QueryRowContext(ctx, query, args...)
}

func (d *TxDatabase) TxExec(tx *sql.Tx, query string, args ...any) error {
	_, err := tx.Exec(query, args...)
	return err
}

func (d *TxDatabase) TxQuery(tx *sql.Tx, query string, args ...any) (*sql.Rows, error) {
	rows, err := tx.Query(query, args...)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (d *TxDatabase) TxQueryRow(tx *sql.Tx, query string, args ...any) *sql.Row {
	return tx.QueryRow(query, args...)
}

type Client interface {
	Database() *Database
	TxDatabase() *TxDatabase
	PingContext(ctx context.Context) error
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	Begin() (*sql.Tx, error)
	Conn(ctx context.Context) (*sql.Conn, error)
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
	Transaction(ctx context.Context, fn func(ctx context.Context, tx *sql.Tx) (any, error)) (any, error)
	Ping() error
	Close() error
}

type postgresClient struct {
	db          *sql.DB
	transaction *WrapperTx
}

func (c *postgresClient) TxDatabase() *TxDatabase {
	return &TxDatabase{}
}

func (c *postgresClient) Database() *Database {
	return &Database{db: c.db}
}

func (c *postgresClient) PingContext(ctx context.Context) error {
	return c.db.PingContext(ctx)
}

func (c *postgresClient) Ping() error {
	return c.db.Ping()
}

func (c *postgresClient) Close() error {
	return c.db.Close()
}

func (c *postgresClient) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return c.db.BeginTx(ctx, opts)
}

func (c *postgresClient) Begin() (*sql.Tx, error) {
	return c.db.Begin()
}

func (c *postgresClient) Conn(ctx context.Context) (*sql.Conn, error) {
	return c.db.Conn(ctx)
}

func (c *postgresClient) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return c.db.PrepareContext(ctx, query)
}

func (c *postgresClient) Transaction(ctx context.Context, fn func(ctx context.Context, tx *sql.Tx) (any, error)) (any, error) {
	return c.transaction.WrapTx(ctx, fn)
}

func NewClient(connection string) (Client, error) {
	db, err := sql.Open("postgres", connection)
	if err != nil {
		return nil, err
	}

	return &postgresClient{db: db, transaction: NewWrapper(db)}, nil
}
