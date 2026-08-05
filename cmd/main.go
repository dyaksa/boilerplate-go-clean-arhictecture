package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/route"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/kafka"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/pqsql"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

type applicationParams struct {
	fx.In

	Lifecycle fx.Lifecycle
	Env       *bootstrap.Env
	Router    *gin.Engine
	Log       log.Logger
	Postgres  pqsql.Client
	Redis     redis.Client
	Producer  kafka.Producer
}

func appOptions() []fx.Option {
	return []fx.Option{
		fx.Provide(
			context.Background,
			bootstrap.NewEnv,
			bootstrap.NewLogger,
			gin.Default,
			bootstrap.NewPostgres,
			bootstrap.NewDerivaleCrypto,
			bootstrap.NewRedisClient,
			bootstrap.NewKafkaSyncProducer,
			kafka.NewSaramaProducer,
			bootstrap.NewContextTimeout,
		),
		fx.Invoke(route.Setup, runApplication),
		fx.StopTimeout(5 * time.Second),
	}
}

func runApplication(p applicationParams) {
	server := &http.Server{
		Addr:    p.Env.Port,
		Handler: p.Router.Handler(),
	}

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
			if err != nil {
				return err
			}

			p.Log.Info("server running on port", log.String("port", p.Env.Port))
			go func() {
				if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
					p.Log.Error("failed to start server", log.Error("error", err))
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			p.Log.Info("shutting down server")
			shutdownErr := server.Shutdown(ctx)

			if p.Producer != nil {
				if err := p.Producer.Close(); err != nil {
					p.Log.Warn("failed to close kafka producer", log.Error("error", err))
				} else {
					p.Log.Info("kafka producer closed")
				}
			}

			if err := p.Redis.Close(); err != nil {
				p.Log.Warn("failed to close redis connection", log.Error("error", err))
			}
			bootstrap.CloseConnection(p.Postgres, p.Log)
			p.Log.Info("server exiting")

			return shutdownErr
		},
	})
}

func main() {
	fx.New(appOptions()...).Run()
}
