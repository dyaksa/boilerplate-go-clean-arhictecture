package bootstrap

import (
	"strings"
	"time"

	"github.com/IBM/sarama"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
)

// NewKafkaSyncProducer menginisialisasi Sarama SyncProducer (plain, tanpa SASL/TLS)
// dengan konfigurasi dari Env. Idempotent producer diaktifkan sesuai env.
func NewKafkaSyncProducer(env *Env, l log.Logger) (sarama.SyncProducer, error) {
	cfg := sarama.NewConfig()

	// Client basics
	cfg.ClientID = env.KafkaClientID
	cfg.Version = parseKafkaVersion(env.KafkaVersion)

	// Producer configs
	cfg.Producer.RequiredAcks = parseProducerAcks(env.KafkaProducerAcks)
	cfg.Producer.Idempotent = env.KafkaProducerIdempotent
	cfg.Producer.Return.Successes = true
	cfg.Producer.Retry.Max = env.KafkaProducerMaxRetries
	cfg.Producer.Retry.Backoff = time.Duration(env.KafkaProducerRetryBackoffMs) * time.Millisecond

	// Idempotent producer best-practice: batasi inflight agar menjaga urutan
	if cfg.Producer.Idempotent {
		cfg.Net.MaxOpenRequests = 1
	}

	// Buat producer
	prod, err := sarama.NewSyncProducer(env.KafkaBrokers, cfg)
	if err != nil {
		l.Warn("failed to create kafka sync producer",
			log.String("brokers", strings.Join(env.KafkaBrokers, ",")),
			log.Error("error", err),
		)
		return nil, err
	}

	l.Info("kafka sync producer created",
		log.String("brokers", strings.Join(env.KafkaBrokers, ",")),
		log.String("client_id", cfg.ClientID),
		log.String("version", env.KafkaVersion),
		log.Bool("idempotent", cfg.Producer.Idempotent),
	)
	return prod, nil
}

// NewKafkaConsumerGroup menginisialisasi Sarama ConsumerGroup (plain)
// dengan konfigurasi dari Env.
func NewKafkaConsumerGroup(env *Env, l log.Logger, group string) (sarama.ConsumerGroup, error) {
	cfg := sarama.NewConfig()

	// Client basics
	cfg.ClientID = env.KafkaClientID
	cfg.Version = parseKafkaVersion(env.KafkaVersion)

	// Consumer configs
	cfg.Consumer.Group.Session.Timeout = time.Duration(env.KafkaConsumerSessionTimeoutMs) * time.Millisecond
	cfg.Consumer.Group.Heartbeat.Interval = time.Duration(env.KafkaConsumerHeartbeatIntervalMs) * time.Millisecond
	cfg.Consumer.Offsets.Initial = parseOffsetReset(env.KafkaConsumerOffsetAutoReset)

	// Buat consumer group
	cg, err := sarama.NewConsumerGroup(env.KafkaBrokers, group, cfg)
	if err != nil {
		l.Warn("failed to create kafka consumer group",
			log.String("brokers", strings.Join(env.KafkaBrokers, ",")),
			log.String("group", group),
			log.Error("error", err),
		)
		return nil, err
	}

	l.Info("kafka consumer group created",
		log.String("brokers", strings.Join(env.KafkaBrokers, ",")),
		log.String("group", group),
		log.String("client_id", cfg.ClientID),
		log.String("version", env.KafkaVersion),
		log.String("offset_reset", env.KafkaConsumerOffsetAutoReset),
	)
	return cg, nil
}

func parseKafkaVersion(ver string) sarama.KafkaVersion {
	v, err := sarama.ParseKafkaVersion(ver)
	if err != nil {
		// Fallback aman ke 2.8.0
		return sarama.V2_8_0_0
	}
	return v
}

func parseProducerAcks(acks string) sarama.RequiredAcks {
	switch strings.ToLower(strings.TrimSpace(acks)) {
	case "all":
		return sarama.WaitForAll
	case "leader", "local":
		return sarama.WaitForLocal
	case "none":
		return sarama.NoResponse
	default:
		return sarama.WaitForAll
	}
}

func parseOffsetReset(reset string) int64 {
	switch strings.ToLower(strings.TrimSpace(reset)) {
	case "earliest", "oldest", "beginning":
		return sarama.OffsetOldest
	case "latest", "newest":
		return sarama.OffsetNewest
	default:
		return sarama.OffsetOldest
	}
}
