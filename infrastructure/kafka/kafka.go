package kafka

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/IBM/sarama"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
)

type Producer interface {
	Send(ctx context.Context, topic string, key []byte, value []byte, headers map[string]string) (partition int32, offset int64, err error)
	Close() error
}

type producer struct {
	p sarama.SyncProducer
	l log.Logger
}

func (s *producer) Close() error {
	return s.p.Close()
}

func (s *producer) Send(ctx context.Context, topic string, key []byte, value []byte, headers map[string]string) (partition int32, offset int64, err error) {
	msg := &sarama.ProducerMessage{
		Topic:     topic,
		Key:       sarama.ByteEncoder(key),
		Value:     sarama.ByteEncoder(value),
		Headers:   toRecordHeader(headers),
		Timestamp: time.Now(),
	}

	partition, offset, err = s.p.SendMessage(msg)
	if err != nil {
		s.l.Warn("kafka send failed", log.String("topic", topic), log.Error("err", err))
		return 0, 0, err
	}

	s.l.Info("kafka send success",
		log.String("topic", topic),
		log.Any("partition", partition),
		log.Any("offset", offset),
	)

	return partition, offset, nil
}

func toRecordHeader(header map[string]string) []sarama.RecordHeader {
	var recorderHeaders = make([]sarama.RecordHeader, 0, len(header))
	for k, v := range header {
		recorderHeaders = append(recorderHeaders, sarama.RecordHeader{
			Key:   []byte(k),
			Value: []byte(v),
		})
	}

	return recorderHeaders
}

func FromRecordsHeader(h []*sarama.RecordHeader) map[string]string {
	if len(h) == 0 {
		return nil
	}

	m := make(map[string]string, len(h))
	for _, rh := range h {
		m[string(rh.Key)] = string(rh.Value)
	}

	return m
}

func NewSaramaProducer(p sarama.SyncProducer, l log.Logger) Producer {
	if p == nil {
		return nil
	}

	return &producer{p: p, l: l}
}

type MessageHandler func(ctx context.Context, msg *sarama.ConsumerMessage) (commit bool, err error)

type groupHandler struct {
	l log.Logger
	h MessageHandler
}

func (g *groupHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (g *groupHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }
func (g *groupHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		ctx := context.Background()
		commit, err := g.h(ctx, msg)
		if err != nil {
			g.l.Warn("consumer handler error",
				log.String("topic", msg.Topic),
				log.Any("partition", msg.Partition),
				log.Any("offset", msg.Offset),
				log.Error("err", err),
			)
		}

		if commit {
			sess.MarkMessage(msg, "")
		}
	}

	return nil
}

type ConsumerRunner interface {
	Run(ctx context.Context) error
	Close() error
}

type consumerRunner struct {
	c      sarama.ConsumerGroup
	topics []string
	l      log.Logger
	h      MessageHandler
}

func (r *consumerRunner) Close() error {
	return r.c.Close()
}

func (r *consumerRunner) Run(ctx context.Context) error {
	handler := &groupHandler{
		l: r.l,
		h: r.h,
	}

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		err := r.c.Consume(ctx, r.topics, handler)
		if err != nil {
			if errors.Is(err, sarama.ErrClosedConsumerGroup) || strings.Contains(strings.ToLower(err.Error()), "closed") {
				r.l.Info("consumer group closed")
				return err
			}

			r.l.Warn("consumer group consume error, will retry", log.Error("error", err))

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(2 * time.Second):
			}
			continue
		}
	}
}

func NewConsumerRunner(c sarama.ConsumerGroup, topics []string, l log.Logger, h MessageHandler) ConsumerRunner {
	return &consumerRunner{
		c: c, topics: topics, l: l, h: h,
	}
}
