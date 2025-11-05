package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/pqsql"
)

// OutboxEvent merepresentasikan baris pada tabel outbox_events.
// Field yang disiapkan cukup untuk publish; jika perlu metadata tambahan, tambahkan sesuai skema migrasi.
type OutboxEvent struct {
	ID            string // uuid
	AggregateType string
	AggregateID   string
	EventType     string
	SchemaVersion int
	Key           []byte            // nullable
	Payload       []byte            // required
	Headers       map[string]string // jsonb
	Status        string            // outbox_status: pending|published|failed
	RetryCount    int
	NextRetryAt   time.Time
	CreatedAt     time.Time
	AvailableAt   time.Time
}

// OutboxRepository mendefinisikan operasi terhadap tabel outbox_events.
type OutboxRepository interface {
	// InsertPendingTx menyimpan event outbox status pending dalam transaksi aplikasi.
	// Catatan: ID (uuid) dihasilkan di sisi aplikasi agar konsisten.
	InsertPendingTx(ctx context.Context, tx *sql.Tx, evt *OutboxEvent) error

	// FetchBatchPendingForUpdateTx mengambil batch event pending yang due (next_retry_at <= now)
	// dan mengunci barisnya (FOR UPDATE SKIP LOCKED) untuk diproses pada transaksi saat ini.
	FetchBatchPendingForUpdateTx(ctx context.Context, tx *sql.Tx, limit int) ([]*OutboxEvent, error)

	// MarkPublishedTx menandai event sebagai published.
	MarkPublishedTx(ctx context.Context, tx *sql.Tx, id string) error

	// ScheduleRetryTx menaikkan retry_count dan menjadwalkan next_retry_at berikutnya.
	ScheduleRetryTx(ctx context.Context, tx *sql.Tx, id string, nextRetryAt time.Time) error

	// MarkFailedTx menandai event sebagai failed (mis. bila melebihi ambang retry internal publisher).
	MarkFailedTx(ctx context.Context, tx *sql.Tx, id string) error
}

type outboxRepository struct {
	db pqsql.Client
}

// NewOutboxRepository membuat implementasi OutboxRepository.
func NewOutboxRepository(db pqsql.Client) OutboxRepository {
	return &outboxRepository{db: db}
}

func (r *outboxRepository) InsertPendingTx(ctx context.Context, tx *sql.Tx, evt *OutboxEvent) error {
	if evt == nil {
		return errors.New("nil outbox event")
	}
	if evt.Headers == nil {
		evt.Headers = map[string]string{}
	}

	headersJSON, err := json.Marshal(evt.Headers)
	if err != nil {
		return err
	}

	// Kolom: id, aggregate_type, aggregate_id, event_type, schema_version, key, payload, headers, status, retry_count, next_retry_at, created_at, available_at
	// created_at dan available_at dibiarkan default NOW() dari DB bila zero value.
	const q = `
		INSERT INTO outbox_events (
			id, aggregate_type, aggregate_id, event_type, schema_version,
			key, payload, headers, status, retry_count, next_retry_at, created_at, available_at
		) VALUES (
			$1,$2,$3,$4,$5,
			$6,$7,$8,$9,$10,$11,
			COALESCE($12, now()), COALESCE($13, now())
		)`

	status := evt.Status
	if status == "" {
		status = "pending"
	}

	// Gunakan TxDatabase untuk eksekusi dalam transaksi.
	return r.db.TxDatabase().TxExecContext(
		ctx,
		tx,
		q,
		evt.ID,
		evt.AggregateType,
		evt.AggregateID,
		evt.EventType,
		evt.SchemaVersion,
		evt.Key, // gunakan []byte langsung untuk kolom bytea (nil jika kosong)
		evt.Payload,
		headersJSON,
		status,
		evt.RetryCount,
		evt.NextRetryAt,
		nullTimeOrNil(evt.CreatedAt),
		nullTimeOrNil(evt.AvailableAt),
	)
}

func (r *outboxRepository) FetchBatchPendingForUpdateTx(ctx context.Context, tx *sql.Tx, limit int) ([]*OutboxEvent, error) {
	if limit <= 0 {
		limit = 100
	}

	const q = `
		SELECT
			id,
			aggregate_type,
			aggregate_id,
			event_type,
			schema_version,
			key,
			payload,
			headers,
			status,
			retry_count,
			next_retry_at,
			created_at,
			available_at
		FROM outbox_events
		WHERE status = 'pending'
		  AND next_retry_at <= now()
		ORDER BY created_at
		LIMIT $1
		FOR UPDATE SKIP LOCKED
	`

	rows, err := r.db.TxDatabase().TxQueryContext(ctx, tx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*OutboxEvent
	for rows.Next() {
		var (
			evt          OutboxEvent
			headersBytes []byte
			keyBytes     []byte
		)

		err := rows.Scan(
			&evt.ID,
			&evt.AggregateType,
			&evt.AggregateID,
			&evt.EventType,
			&evt.SchemaVersion,
			&keyBytes,
			&evt.Payload,
			&headersBytes,
			&evt.Status,
			&evt.RetryCount,
			&evt.NextRetryAt,
			&evt.CreatedAt,
			&evt.AvailableAt,
		)
		if err != nil {
			return nil, err
		}

		evt.Key = keyBytes

		// Unmarshal headers jsonb -> map
		if len(headersBytes) > 0 {
			if err := json.Unmarshal(headersBytes, &evt.Headers); err != nil {
				// Jika gagal parsing headers, jangan gagal total: set empty map
				evt.Headers = map[string]string{}
			}
		} else {
			evt.Headers = map[string]string{}
		}

		results = append(results, &evt)
	}

	return results, rows.Err()
}

func (r *outboxRepository) MarkPublishedTx(ctx context.Context, tx *sql.Tx, id string) error {
	const q = `
		UPDATE outbox_events
		SET status = 'published'
		WHERE id = $1
	`
	return r.db.TxDatabase().TxExecContext(ctx, tx, q, id)
}

func (r *outboxRepository) ScheduleRetryTx(ctx context.Context, tx *sql.Tx, id string, nextRetryAt time.Time) error {
	const q = `
		UPDATE outbox_events
		SET retry_count = retry_count + 1,
		    next_retry_at = $2
		WHERE id = $1
	`
	return r.db.TxDatabase().TxExecContext(ctx, tx, q, id, nextRetryAt)
}

func (r *outboxRepository) MarkFailedTx(ctx context.Context, tx *sql.Tx, id string) error {
	const q = `
		UPDATE outbox_events
		SET status = 'failed'
		WHERE id = $1
	`
	return r.db.TxDatabase().TxExecContext(ctx, tx, q, id)
}

// Catatan: kolom key bertipe bytea; gunakan evt.Key ([]byte) langsung pada argumen query.
// Tidak diperlukan helper konversi.

func nullTimeOrNil(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}
