package kafka

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/IBM/sarama"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
)

// Producer adalah abstraksi publisher Kafka yang menyederhanakan pengiriman
// pesan dengan headers. Nilai (payload) diasumsikan sudah dalam bentuk final
// (misal Protobuf bytes).
type Producer interface {
	// Send mengirim pesan ke topic dengan key, value (bytes), dan headers string.
	// Mengembalikan partition dan offset ketika berhasil.
	Send(ctx context.Context, topic string, key []byte, value []byte, headers map[string]string) (partition int32, offset int64, err error)
	Close() error
}

// SaramaProducer adalah implementasi Producer menggunakan sarama.SyncProducer.
type SaramaProducer struct {
	p sarama.SyncProducer
	l log.Logger
}

// NewSaramaProducer membungkus sarama.SyncProducer ke interface Producer.
func NewSaramaProducer(p sarama.SyncProducer, l log.Logger) Producer {
	return &SaramaProducer{p: p, l: l}
}

func (sp *SaramaProducer) Send(ctx context.Context, topic string, key []byte, value []byte, headers map[string]string) (int32, int64, error) {
	msg := &sarama.ProducerMessage{
		Topic:     topic,
		Key:       sarama.ByteEncoder(key),
		Value:     sarama.ByteEncoder(value),
		Headers:   toRecordHeaders(headers),
		Timestamp: time.Now(),
	}

	partition, offset, err := sp.p.SendMessage(msg)
	if err != nil {
		sp.l.Warn("kafka send failed",
			log.String("topic", topic),
			log.Error("error", err),
		)
		return 0, 0, err
	}

	sp.l.Info("kafka send success",
		log.String("topic", topic),
		log.Any("partition", partition),
		log.Any("offset", offset),
	)
	return partition, offset, nil
}

func (sp *SaramaProducer) Close() error {
	return sp.p.Close()
}

// toRecordHeaders mengubah map[string]string ke []sarama.RecordHeader.
func toRecordHeaders(m map[string]string) []sarama.RecordHeader {
	if len(m) == 0 {
		return nil
	}
	h := make([]sarama.RecordHeader, 0, len(m))
	for k, v := range m {
		h = append(h, sarama.RecordHeader{Key: []byte(k), Value: []byte(v)})
	}
	return h
}

// FromRecordHeaders mengubah []sarama.RecordHeader ke map[string]string.
func FromRecordHeaders(h []*sarama.RecordHeader) map[string]string {
	if len(h) == 0 {
		return nil
	}
	m := make(map[string]string, len(h))
	for _, rh := range h {
		m[string(rh.Key)] = string(rh.Value)
	}
	return m
}

// MessageHandler adalah fungsi callback untuk memproses pesan dari ConsumerGroup.
// return commit=true untuk menandai offset sebagai processed (MarkMessage), commit=false untuk tidak commit.
type MessageHandler func(ctx context.Context, msg *sarama.ConsumerMessage) (commit bool, err error)

// groupHandler mengimplementasikan sarama.ConsumerGroupHandler dan mendelegasikan
// pemrosesan pesan ke MessageHandler.
type groupHandler struct {
	l log.Logger
	h MessageHandler
}

func (g *groupHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (g *groupHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (g *groupHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		// Gunakan context tanpa deadline; pembatalan ditangani oleh loop Consume.
		ctx := context.Background()

		commit, err := g.h(ctx, msg)
		if err != nil {
			g.l.Warn("consumer handler error",
				log.String("topic", msg.Topic),
				log.Any("partition", msg.Partition),
				log.Any("offset", msg.Offset),
				log.Error("error", err),
			)
		}

		if commit {
			sess.MarkMessage(msg, "")
		}
	}
	return nil
}

// ConsumerRunner menjalankan loop konsumsi ConsumerGroup secara resilient.
// Ia akan menangani rebalancing dan error umum, serta berhenti ketika context selesai.
type ConsumerRunner struct {
	cg     sarama.ConsumerGroup
	topics []string
	l      log.Logger
	h      MessageHandler
}

// NewConsumerRunner membuat runner untuk menjalankan cg.Consume pada daftar topics.
func NewConsumerRunner(cg sarama.ConsumerGroup, topics []string, l log.Logger, h MessageHandler) *ConsumerRunner {
	return &ConsumerRunner{
		cg:     cg,
		topics: topics,
		l:      l,
		h:      h,
	}
}

// Run menjalankan loop konsumsi hingga context dibatalkan.
// Ia melakukan retry pada error non-fatal dan melanjutkan loop saat rebalancing.
func (r *ConsumerRunner) Run(ctx context.Context) error {
	handler := &groupHandler{
		l: r.l,
		h: r.h,
	}

	for {
		// Jika context selesai, hentikan loop.
		if ctx.Err() != nil {
			return ctx.Err()
		}

		err := r.cg.Consume(ctx, r.topics, handler)
		if err != nil {
			// Jika consumer group sudah ditutup, keluar.
			if errors.Is(err, sarama.ErrClosedConsumerGroup) || strings.Contains(strings.ToLower(err.Error()), "closed") {
				r.l.Info("consumer group closed")
				return err
			}

			// Log dan coba ulang setelah jeda singkat.
			r.l.Warn("consumer group consume error, will retry",
				log.Error("error", err),
			)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(2 * time.Second):
			}
			continue
		}
	}
}

// Close menutup ConsumerGroup yang dipakai runner.
func (r *ConsumerRunner) Close() error {
	return r.cg.Close()
}
