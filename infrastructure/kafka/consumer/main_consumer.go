package consumer

import (
	"context"
	"time"

	"github.com/IBM/sarama"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/kafka"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/redis/go-redis/v9"
)

type DomainHandler interface {
	Handle(ctx context.Context, payload []byte, headers map[string]string) error
}

type MainConsumer struct {
	runner  kafka.ConsumerRunner
	prod    kafka.Producer
	rdb     redis.UniversalClient
	env     *bootstrap.Env
	l       log.Logger
	handler DomainHandler
}

func NewMainConsumer(
	cg sarama.ConsumerGroup,
	producer kafka.Producer,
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
	mc.runner = kafka.NewConsumerRunner(cg, topics, l, mc.handleMessage)
	return mc
}

func (mc *MainConsumer) Close() error {
	return mc.runner.Close()
}

func (mc *MainConsumer) Start(ctx context.Context) error {
	return mc.runner.Run(ctx)
}

func (mc *MainConsumer) handleMessage(ctx context.Context, msg *sarama.ConsumerMessage) (bool, error) {
	headers := kafka.FromRecordsHeader(msg.Headers)
	idKey := string(msg.Key)
	if idKey == "" {
		if v, ok := headers["event_id"]; ok && v != "" {
			idKey = v
		}
	}

	cacheKey := "kafka:consumed:" + idKey
	if idKey != "" {
		if err := mc.rdb.Get(ctx, cacheKey); err == nil {
			mc.l.Info("idempotency skip - already processed",
				log.String("topic", msg.Topic),
				log.String("key", idKey),
				log.Any("partition", msg.Partition),
				log.Any("offset", msg.Offset),
			)
			return true, nil
		}
	}

	if err := mc.handler.Handle(ctx, msg.Value, headers); err != nil {
		attempt := kafka.GetAttempt(headers) + 1
		h := kafka.EnsureHeadersCopy(headers)
		kafka.SetAttempt(h, attempt)
		h[kafka.HeaderOriginalTopic] = mc.env.KafkaMainTopic
		h[kafka.HeaderNextRetryAt] = kafka.EpochMillis(time.Now().Add(1 * time.Minute))

		_, _, sendError := mc.prod.Send(ctx, mc.env.KafkaRetry1Topic, msg.Key, msg.Value, h)
		if sendError != nil {
			mc.l.Warn("forward retry.1 failed",
				log.String("topic", mc.env.KafkaRetry1Topic),
				log.Error("error", sendError))
			return false, err
		}

		mc.l.Warn("forwarded to retry.1",
			log.String("original topic", mc.env.KafkaMainTopic),
			log.Any("attempt", attempt), log.String("key", idKey))

		return true, nil
	}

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
