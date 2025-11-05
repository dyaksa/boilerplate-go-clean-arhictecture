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

// RetryConsumer mengkonsumsi topik retry bertingkat, melakukan delay sesuai header next_retry_at,
// dan jika tetap gagal akan meneruskan ke tier selanjutnya atau DLQ (untuk tier 3).
type RetryConsumer struct {
	tier          int
	runner        *infraKafka.ConsumerRunner
	prod          infraKafka.Producer
	rdb           redis.UniversalClient
	env           *bootstrap.Env
	l             log.Logger
	handler       DomainHandler
	topic         string
	nextTopic     string
	fallbackDelay time.Duration
}

// NewRetryConsumer membuat consumer untuk tier retry (1, 2, 3).
// - tier 1: topic retry.1, fallback delay 1m, nextTopic retry.2
// - tier 2: topic retry.2, fallback delay 2m, nextTopic retry.3
// - tier 3: topic retry.3, fallback delay 4m, nextTopic = DLQ
func NewRetryConsumer(
	cg sarama.ConsumerGroup,
	tier int,
	producer infraKafka.Producer,
	rdb redis.UniversalClient,
	env *bootstrap.Env,
	l log.Logger,
	handler DomainHandler,
) *RetryConsumer {
	rc := &RetryConsumer{
		tier:    tier,
		prod:    producer,
		rdb:     rdb,
		env:     env,
		l:       l,
		handler: handler,
	}

	switch tier {
	case 1:
		rc.topic = env.KafkaRetry1Topic
		rc.nextTopic = env.KafkaRetry2Topic
		rc.fallbackDelay = 1 * time.Minute
	case 2:
		rc.topic = env.KafkaRetry2Topic
		rc.nextTopic = env.KafkaRetry3Topic
		rc.fallbackDelay = 2 * time.Minute
	default: // 3
		rc.topic = env.KafkaRetry3Topic
		rc.nextTopic = env.KafkaDlqTopic
		rc.fallbackDelay = 4 * time.Minute
	}

	topics := []string{rc.topic}
	rc.runner = infraKafka.NewConsumerRunner(cg, topics, l, rc.handleMessage)
	return rc
}

func (rc *RetryConsumer) Start(ctx context.Context) error {
	return rc.runner.Run(ctx)
}

func (rc *RetryConsumer) Stop() error {
	return rc.runner.Close()
}

func (rc *RetryConsumer) handleMessage(ctx context.Context, msg *sarama.ConsumerMessage) (bool, error) {
	headers := infraKafka.FromRecordHeaders(msg.Headers)

	// Delay konsumsi hingga next_retry_at jika ada, atau gunakan fallback per-tier.
	if d, ok := infraKafka.RemainingSleep(headers, rc.fallbackDelay); ok && d > 0 {
		timer := time.NewTimer(d)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false, ctx.Err()
		case <-timer.C:
		}
	}

	// Idempotensi menggunakan event_id (key) agar tidak memproses berulang antar tier.
	idKey := string(msg.Key)
	if idKey == "" {
		if v, ok := headers["event_id"]; ok && v != "" {
			idKey = v
		}
	}
	cacheKey := "kafka:consumed:" + idKey
	if idKey != "" {
		if _, err := rc.rdb.Get(ctx, cacheKey).Result(); err == nil {
			rc.l.Info("idempotent skip - already processed",
				log.String("topic", msg.Topic),
				log.String("key", idKey),
				log.Any("partition", msg.Partition),
				log.Any("offset", msg.Offset),
			)
			return true, nil
		}
	}

	// Proses bisnis
	if err := rc.handler.Handle(ctx, msg.Value, headers); err != nil {
		// Gagal proses -> forward ke next tier atau DLQ
		attempt := infraKafka.GetAttempt(headers) + 1
		h := infraKafka.EnsureHeadersCopy(headers)
		infraKafka.SetAttempt(h, attempt)

		// original_topic tetap dipertahankan; jika belum ada, set dari env main topic.
		if _, ok := h[infraKafka.HeaderOriginalTopic]; !ok || h[infraKafka.HeaderOriginalTopic] == "" {
			h[infraKafka.HeaderOriginalTopic] = rc.env.KafkaMainTopic
		}

		targetTopic := rc.nextTopic

		// Atur next_retry_at untuk tier 1->2 (2m) dan tier 2->3 (4m).
		// Untuk tier 3 (ke DLQ) tidak perlu next_retry_at.
		if rc.tier == 1 {
			h[infraKafka.HeaderNextRetryAt] = infraKafka.EpochMillis(time.Now().Add(2 * time.Minute))
		} else if rc.tier == 2 {
			h[infraKafka.HeaderNextRetryAt] = infraKafka.EpochMillis(time.Now().Add(4 * time.Minute))
		} else {
			// tier 3 -> DLQ, sertakan alasan error
			h[infraKafka.HeaderErrorReason] = err.Error()
		}

		_, _, sendErr := rc.prod.Send(ctx, targetTopic, msg.Key, msg.Value, h)
		if sendErr != nil {
			rc.l.Warn("forward to next tier/DLQ failed",
				log.String("from_topic", rc.topic),
				log.String("to_topic", targetTopic),
				log.Error("error", sendErr),
			)
			// Jangan commit agar pesan dapat dicoba ulang konsumsi pada tier saat ini.
			return false, err
		}

		// Commit setelah berhasil forward agar tidak mengulang pesan ini di tier saat ini.
		rc.l.Warn("forwarded after failure",
			log.String("from_topic", rc.topic),
			log.String("to_topic", targetTopic),
			log.String("key", idKey),
			log.Any("attempt", attempt),
		)
		return true, err
	}

	// Sukses -> tandai idempotensi
	if idKey != "" {
		_ = rc.rdb.SetNX(ctx, cacheKey, true, 24*time.Hour).Err()
	}

	rc.l.Info("retry message processed",
		log.String("topic", msg.Topic),
		log.String("key", idKey),
		log.Any("partition", msg.Partition),
		log.Any("offset", msg.Offset),
		log.Any("tier", rc.tier),
	)
	return true, nil
}
