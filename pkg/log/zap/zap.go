package zap

import (
	"time"

	"github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log"
	uberzap "go.uber.org/zap"
)

type Logger struct {
	logger *uberzap.Logger
}

func New(logger *uberzap.Logger) *Logger {
	return &Logger{logger: logger}
}

func (l *Logger) Info(msg string, fn ...log.LoggerContextFn) {
	l.logger.Info(msg, newLoggerContext(fn...).fields...)
}

func (l *Logger) Error(msg string, fn ...log.LoggerContextFn) {
	l.logger.Error(msg, newLoggerContext(fn...).fields...)
}

func (l *Logger) Warn(msg string, fn ...log.LoggerContextFn) {
	l.logger.Warn(msg, newLoggerContext(fn...).fields...)
}

func (l *Logger) Debug(msg string, fn ...log.LoggerContextFn) {
	l.logger.Debug(msg, newLoggerContext(fn...).fields...)
}

func (l *Logger) Fatal(msg string, fn ...log.LoggerContextFn) {
	l.logger.Fatal(msg, newLoggerContext(fn...).fields...)
}

func (l *Logger) Panic(msg string, fn ...log.LoggerContextFn) {
	l.logger.Panic(msg, newLoggerContext(fn...).fields...)
}

type loggerContext struct {
	fields []uberzap.Field
}

func newLoggerContext(fn ...log.LoggerContextFn) *loggerContext {
	ctx := &loggerContext{fields: make([]uberzap.Field, 0, len(fn))}
	for _, f := range fn {
		f(ctx)
	}
	return ctx
}

func (lc *loggerContext) Any(key string, value any) {
	lc.fields = append(lc.fields, uberzap.Any(key, value))
}

func (lc *loggerContext) Bool(key string, value bool) {
	lc.fields = append(lc.fields, uberzap.Bool(key, value))
}

func (lc *loggerContext) Bytes(key string, value []byte) {
	lc.fields = append(lc.fields, uberzap.Binary(key, value))
}

func (lc *loggerContext) String(key string, value string) {
	lc.fields = append(lc.fields, uberzap.String(key, value))
}

func (lc *loggerContext) Float64(key string, value float64) {
	lc.fields = append(lc.fields, uberzap.Float64(key, value))
}

func (lc *loggerContext) Int64(key string, value int64) {
	lc.fields = append(lc.fields, uberzap.Int64(key, value))
}

func (lc *loggerContext) Uint64(key string, value uint64) {
	lc.fields = append(lc.fields, uberzap.Uint64(key, value))
}

func (lc *loggerContext) Time(key string, value time.Time) {
	lc.fields = append(lc.fields, uberzap.Time(key, value))
}

func (lc *loggerContext) Duration(key string, value time.Duration) {
	lc.fields = append(lc.fields, uberzap.Duration(key, value))
}

func (lc *loggerContext) Error(key string, err error) {
	lc.fields = append(lc.fields, uberzap.NamedError(key, err))
}
