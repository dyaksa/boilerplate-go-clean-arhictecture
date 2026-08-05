package bootstrap

import (
	"testing"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/kafka"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log/logrus"
)

func TestKafkaProducerAllowsUnavailableClient(t *testing.T) {
	logger, err := logrus.New()
	if err != nil {
		t.Fatalf("create logger: %v", err)
	}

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
