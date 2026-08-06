package zap_test

import (
	"errors"
	"testing"

	"github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log"
	zaplog "github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log/zap"
	uberzap "go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestLoggerWritesStructuredFields(t *testing.T) {
	core, recorded := observer.New(zapcore.InfoLevel)
	var logger log.Logger = zaplog.New(uberzap.New(core))

	logger.Info("service started",
		log.String("service", "api"),
		log.Bool("ready", true),
		log.Int64("attempt", 3),
		log.Error("error", errors.New("boom")),
	)

	entries := recorded.All()
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
	if entries[0].Message != "service started" {
		t.Fatalf("message = %q, want %q", entries[0].Message, "service started")
	}

	fields := entries[0].ContextMap()
	want := map[string]any{
		"service": "api",
		"ready":   true,
		"attempt": int64(3),
		"error":   "boom",
	}
	for key, value := range want {
		if fields[key] != value {
			t.Errorf("field %q = %#v, want %#v", key, fields[key], value)
		}
	}
}
