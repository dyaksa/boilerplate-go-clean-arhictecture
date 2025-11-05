package outbox

import (
	"context"
	"database/sql"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/kafka"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/pqsql"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/repository"
)

// Config konfigurasi untuk OutboxPublisher.
type Config struct {
	// BatchLimit jumlah maksimal event yang di-claim per sweep.
	BatchLimit int
	// SweepInterval jeda antar sweep untuk memeriksa event pending.
	SweepInterval time.Duration
	// MaxPublishAttempts batas usaha publish internal sebelum ditandai failed (diagnostik).
	// Catatan: ini hanya untuk publisher outbox, tidak berkaitan dengan retry tier di konsumsi.
	MaxPublishAttempts int
}

// Publisher melakukan sweeping tabel outbox_events (status pending, next_retry_at <= now)
// lalu mem-publish ke Kafka dan mengubah status sesuai hasil.
type Publisher struct {
	cfg      Config
	db       pqsql.Client
	producer kafka.Producer
	l        log.Logger
	topic    string
	repo     repository.OutboxRepository
}

// NewPublisher membuat instance Publisher.
func NewPublisher(cfg Config, db pqsql.Client, prod kafka.Producer, l log.Logger, env *bootstrap.Env) *Publisher {
	if cfg.BatchLimit <= 0 {
		cfg.BatchLimit = 100
	}
	if cfg.SweepInterval <= 0 {
		cfg.SweepInterval = 500 * time.Millisecond
	}
	if cfg.MaxPublishAttempts <= 0 {
		cfg.MaxPublishAttempts = 6 // batas internal, misal 6 kali dengan backoff naik
	}

	return &Publisher{
		cfg:      cfg,
		db:       db,
		producer: prod,
		l:        l,
		topic:    env.KafkaMainTopic,
		repo:     repository.NewOutboxRepository(db),
	}
}

// Start menjalankan loop publisher hingga context dibatalkan.
func (p *Publisher) Start(ctx context.Context) {
	ticker := time.NewTicker(p.cfg.SweepInterval)
	defer ticker.Stop()

	p.l.Info("outbox publisher started",
		log.Any("batch_limit", p.cfg.BatchLimit),
		log.Any("sweep_interval_ms", p.cfg.SweepInterval.Milliseconds()),
		log.String("topic", p.topic),
	)

	for {
		select {
		case <-ctx.Done():
			p.l.Info("outbox publisher stopped")
			return
		case <-ticker.C:
			p.sweepOnce(ctx)
		}
	}
}

// sweepOnce mengambil batch event pending dan memproses publish di dalam transaksi.
// Menggunakan SELECT ... FOR UPDATE SKIP LOCKED untuk menghindari kontensi ketika ada lebih dari satu worker.
func (p *Publisher) sweepOnce(ctx context.Context) {
	_, err := p.db.Transaction(ctx, func(ctx context.Context, tx *sql.Tx) (any, error) {
		events, err := p.repo.FetchBatchPendingForUpdateTx(ctx, tx, p.cfg.BatchLimit)
		if err != nil {
			return nil, err
		}
		if len(events) == 0 {
			return nil, nil
		}

		for _, evt := range events {
			// Publish ke topik utama
			_, _, sendErr := p.producer.Send(ctx, p.topic, evt.Key, evt.Payload, evt.Headers)
			if sendErr == nil {
				// Berhasil publish -> mark published
				if err := p.repo.MarkPublishedTx(ctx, tx, evt.ID); err != nil {
					p.l.Warn("failed mark published", log.Error("error", err))
					// Jika gagal update status, rollback akan dilakukan oleh wrapper
					return nil, err
				}
				continue
			}

			// Gagal publish -> jadwalkan retry internal outbox publisher
			nextRetry := p.computeBackoffNextRetry(evt.RetryCount)
			if evt.RetryCount+1 >= p.cfg.MaxPublishAttempts {
				// Melebihi batas internal -> tandai failed
				if err := p.repo.MarkFailedTx(ctx, tx, evt.ID); err != nil {
					p.l.Warn("failed mark failed", log.Error("error", err))
					return nil, err
				}
				p.l.Warn("outbox publish failed and marked as failed",
					log.String("event_id", evt.ID),
					log.Any("retry_count", evt.RetryCount),
					log.Error("error", sendErr),
				)
			} else {
				if err := p.repo.ScheduleRetryTx(ctx, tx, evt.ID, nextRetry); err != nil {
					p.l.Warn("failed schedule retry", log.Error("error", err))
					return nil, err
				}
				p.l.Warn("outbox publish failed, scheduled retry",
					log.String("event_id", evt.ID),
					log.Any("current_retry", evt.RetryCount),
					log.Any("next_retry_at", nextRetry),
					log.Error("error", sendErr),
				)
			}
		}

		return nil, nil
	})

	if err != nil {
		p.l.Warn("outbox sweep transaction failed", log.Error("error", err))
	}
}

// computeBackoffNextRetry menentukan waktu retry berikutnya.
// Strategi: exponential backoff berbasis detik: 5s * 2^retry_count, maksimal 5 menit.
func (p *Publisher) computeBackoffNextRetry(currentRetry int) time.Time {
	// retry_count 0 -> 5s, 1 -> 10s, 2 -> 20s, dst. cap di 5m.
	base := 5 * time.Second
	delay := base * time.Duration(1<<currentRetry)
	if delay > 5*time.Minute {
		delay = 5 * time.Minute
	}
	return time.Now().Add(delay)
}
