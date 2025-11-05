package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/route"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/kafka/consumer"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/outbox"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/idempotency"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/gin-gonic/gin"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	app := bootstrap.App(ctx)

	defer app.CloseConnection()

	env := app.Env
	router := app.Router
	l := app.Log
	db := app.Postgres
	crypto := app.Crypto

	timeout := time.Duration(env.ContextTimeout) * time.Second

	store := idempotency.NewRedisCashe(app.Redis.GetClient())
	idempotencyMiddleware := idempotency.New(store, "X-Request-ID", &idempotency.Options{
		ErrorHandler: func(c *gin.Context, err error) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": err.Error(),
			})
		},
		CacheTTL: 60 * time.Minute,
		LockTTL:  60 * time.Minute,
	})

	router.Use(idempotencyMiddleware)
	route.Setup(env, timeout, db, l, crypto, router)

	// Start Outbox Publisher background worker
	pubCfg := outbox.Config{
		BatchLimit:         100,
		SweepInterval:      500 * time.Millisecond,
		MaxPublishAttempts: 6,
	}
	publisher := outbox.NewPublisher(pubCfg, db, app.KafkaProducer, l, env)
	go publisher.Start(ctx)

	// Start Kafka Consumers: main and retry tiers (1m, 2m, 4m), then DLQ
	// Domain handler placeholder: implement sesuai kebutuhan domain Anda
	handler := consumer.DomainHandlerFunc(func(ctx context.Context, payload []byte, headers map[string]string) error {
		// TODO: implement business processing of payload and headers
		return nil
	})

	// Main consumer
	if mainCG, err := bootstrap.NewKafkaConsumerGroup(env, l, env.KafkaMainConsumerGroup); err != nil {
		l.Warn("failed init main consumer group", log.Error("error", err))
	} else {
		mc := consumer.NewMainConsumer(mainCG, app.KafkaProducer, app.Redis.GetClient(), env, l, handler)
		go func() {
			if err := mc.Start(ctx); err != nil {
				l.Warn("main consumer stopped", log.Error("error", err))
			}
		}()
	}

	// Retry tier 1
	if retry1CG, err := bootstrap.NewKafkaConsumerGroup(env, l, env.KafkaRetry1ConsumerGroup); err != nil {
		l.Warn("failed init retry1 consumer group", log.Error("error", err))
	} else {
		rc1 := consumer.NewRetryConsumer(retry1CG, 1, app.KafkaProducer, app.Redis.GetClient(), env, l, handler)
		go func() {
			if err := rc1.Start(ctx); err != nil {
				l.Warn("retry1 consumer stopped", log.Error("error", err))
			}
		}()
	}

	// Retry tier 2
	if retry2CG, err := bootstrap.NewKafkaConsumerGroup(env, l, env.KafkaRetry2ConsumerGroup); err != nil {
		l.Warn("failed init retry2 consumer group", log.Error("error", err))
	} else {
		rc2 := consumer.NewRetryConsumer(retry2CG, 2, app.KafkaProducer, app.Redis.GetClient(), env, l, handler)
		go func() {
			if err := rc2.Start(ctx); err != nil {
				l.Warn("retry2 consumer stopped", log.Error("error", err))
			}
		}()
	}

	// Retry tier 3 -> DLQ
	if retry3CG, err := bootstrap.NewKafkaConsumerGroup(env, l, env.KafkaRetry3ConsumerGroup); err != nil {
		l.Warn("failed init retry3 consumer group", log.Error("error", err))
	} else {
		rc3 := consumer.NewRetryConsumer(retry3CG, 3, app.KafkaProducer, app.Redis.GetClient(), env, l, handler)
		go func() {
			if err := rc3.Start(ctx); err != nil {
				l.Warn("retry3 consumer stopped", log.Error("error", err))
			}
		}()
	}

	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", env.Port),
		Handler: app.Router.Handler(),
	}

	l.Info("Starting Server", log.String("PORT", env.Port))

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			l.Fatal("failed to start server", log.Error("error", err))
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancel()
	l.Info("Shutting down server...")

	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelTimeout()
	if err := server.Shutdown(ctxTimeout); err != nil {
		l.Info("Server Shutdown:", log.Error("err", err))
	}
	l.Info("Server exiting")
}
