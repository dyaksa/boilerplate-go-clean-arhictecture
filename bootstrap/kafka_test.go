package bootstrap

import (
	"testing"

	"github.com/dyaksa/boilerplate-go-clean-architecture/infrastructure/kafka"
	zaplog "github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log/zap"
	uberzap "go.uber.org/zap"
)

func TestKafkaProducerAllowsUnavailableClient(t *testing.T) {
	logger := zaplog.New(uberzap.NewNop())

	env := &Env{
		KafkaVersion:            "2.8.0",
		KafkaProducerAcks:       "none",
		KafkaProducerIdempotent: true,
	}

	producer := kafka.NewSaramaProducer(NewKafkaSyncProducer(env, logger), logger)
	if producer != nil {
		t.Fatal("expected no producer when Kafka client is unavailable")
	}
}
