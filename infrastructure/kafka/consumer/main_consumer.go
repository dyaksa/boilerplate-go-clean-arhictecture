package consumer

import (
	"context"
	"time"

	"github.com/IBM/sarama"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	infraKafka "github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/kafka"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/redis/go-redis/v9"
)

// DomainHandler adalah kontrak pemrosesan bisnis untuk payload event.
// Implementasikan handler sesuai kebutuhan domain Anda.
type DomainHandler interface {
	Handle(ctx context.Context, payload []byte, headers map[string]string) error
}

// MainConsumer mengkonsumsi topik utama (myapp.event.v1), menerapkan idempotensi,
// dan jika gagal akan meneruskan pesan ke retry.1 dengan header next_retry_at = now + 1m.
type MainConsumer struct {
	runner  *infraKafka.ConsumerRunner
	prod    infraKafka.Producer
	rdb     redis.UniversalClient
	env     *bootstrap.Env
	l       log.Logger
	handler DomainHandler
}

// NewMainConsumer membangun consumer untuk topik utama dengan ConsumerGroup yang diberikan.
func NewMainConsumer(
	cg sarama.ConsumerGroup,
	producer infraKafka.Producer,
	rdb redis.UniversalClient,
	env *bootstrap.Env,
	l log.Logger,
	handler DomainHandler,
) *MainConsumer {
	mc := &MainConsumer{
		prod:    producer,
		rdb:     rdb,
		env:     env,
		l:       l,
		handler: handler,
	}
	topics := []string{env.KafkaMainTopic}
	mc.runner = infraKafka.NewConsumerRunner(cg, topics, l, mc.handleMessage)
	return mc
}

// Start menjalankan konsumsi hingga context dibatalkan.
func (mc *MainConsumer) Start(ctx context.Context) error {
	return mc.runner.Run(ctx)
}

// Stop menutup consumer group runner.
func (mc *MainConsumer) Stop() error {
	return mc.runner.Close()
}

// handleMessage adalah callback yang dieksekusi untuk tiap pesan yang diterima.
func (mc *MainConsumer) handleMessage(ctx context.Context, msg *sarama.ConsumerMessage) (bool, error) {
	headers := infraKafka.FromRecordHeaders(msg.Headers)

	// Idempotensi berbasis event key (disarankan key = event_id).
	idKey := string(msg.Key)
	if idKey == "" {
		// fallback ke header "event_id" bila tersedia (sesuai envelope)
		if v, ok := headers["event_id"]; ok && v != "" {
			idKey = v
		}
	}
	// Jika masih kosong, kita tidak bisa melakukan idempotensi yang kuat.
	// Tetap lanjutkan proses.
	cacheKey := "kafka:consumed:" + idKey

	// Cek idempotensi: bila sudah ada, anggap sudah diproses -> commit offset.
	if idKey != "" {
		if _, err := mc.rdb.Get(ctx, cacheKey).Result(); err == nil {
			mc.l.Info("idempotent skip - already processed",
				log.String("topic", msg.Topic),
				log.String("key", idKey),
				log.Any("partition", msg.Partition),
				log.Any("offset", msg.Offset),
			)
			return true, nil
		}
	}

	// Proses bisnis
	if err := mc.handler.Handle(ctx, msg.Value, headers); err != nil {
		// Kegagalan -> kirim ke retry.1 dengan attempt++ dan next_retry_at = now + 1m
		attempt := infraKafka.GetAttempt(headers) + 1
		h := infraKafka.EnsureHeadersCopy(headers)
		infraKafka.SetAttempt(h, attempt)
		h[infraKafka.HeaderOriginalTopic] = mc.env.KafkaMainTopic
		h[infraKafka.HeaderNextRetryAt] = infraKafka.EpochMillis(time.Now().Add(1 * time.Minute))

		_, _, sendErr := mc.prod.Send(ctx, mc.env.KafkaRetry1Topic, msg.Key, msg.Value, h)
		if sendErr != nil {
			mc.l.Warn("forward to retry.1 failed",
				log.String("topic", mc.env.KafkaRetry1Topic),
				log.Error("error", sendErr),
			)
			// Jangan commit agar bisa dicoba lagi oleh consumer (tergantung policy).
			return false, err
		}

		mc.l.Warn("forwarded to retry.1",
			log.String("original_topic", mc.env.KafkaMainTopic),
			log.Any("attempt", attempt),
			log.String("key", idKey),
		)
		// Commit pesan utama setelah berhasil forward.
		return true, err
	}

	// Pemrosesan sukses -> set idempotensi agar duplicate tidak diproses lagi.
	if idKey != "" {
		_ = mc.rdb.SetNX(ctx, cacheKey, true, 24*time.Hour).Err()
	}

	mc.l.Info("message processed",
		log.String("topic", msg.Topic),
		log.String("key", idKey),
		log.Any("partition", msg.Partition),
		log.Any("offset", msg.Offset),
	)
	return true, nil
}
