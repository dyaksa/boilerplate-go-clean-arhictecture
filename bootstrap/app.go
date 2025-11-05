package bootstrap

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/crypto"
	infraKafka "github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/kafka"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/pqsql"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log/logrus"
	"github.com/gin-gonic/gin"
	"github.com/valyala/fasthttp"
)

type Application struct {
	Env           *Env
	Router        *gin.Engine
	Log           log.Logger
	Postgres      pqsql.Client
	Redis         redis.Client
	Crypto        crypto.Crypto
	KafkaProducer infraKafka.Producer
}

func App(ctx context.Context) *Application {
	app := &Application{
		Env:    NewEnv(ctx),
		Router: gin.Default(),
	}

	ll, err := logrus.New(
		logrus.WithLevel("info"),
		logrus.WithJSONFormatter(),
	)

	if err != nil {
		panic(err)
	}

	app.Log = ll
	app.Postgres = NewPostgres(app.Env, app.Log)
	app.Crypto = NewDerivaleCrypto(app.Log)
	app.Redis = NewRedisClient(app.Env, app.Log)

	// Inisialisasi Kafka SyncProducer (Sarama) dan bungkus ke infraKafka.Producer
	if sp, err := NewKafkaSyncProducer(app.Env, app.Log); err != nil {
		app.Log.Warn("failed to init kafka sync producer", log.Error("error", err))
	} else {
		app.KafkaProducer = infraKafka.NewSaramaProducer(sp, app.Log)
		app.Log.Info("kafka producer initialized")
	}

	return app
}

func (app *Application) CloseConnection() {
	// Tutup Kafka producer bila ada
	if app.KafkaProducer != nil {
		if err := app.KafkaProducer.Close(); err != nil {
			app.Log.Warn("failed to close kafka producer", log.Error("error", err))
		} else {
			app.Log.Info("kafka producer closed")
		}
	}

	CloseConnection(app.Postgres, app.Log)
}

func (app *Application) WrapHandler(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		// next adalah handler yang akan dipanggil
		next(ctx)

		// Log informasi request, termasuk latency
		app.Log.Info("request",
			log.String("path", string(ctx.Path())),
			log.String("method", string(ctx.Method())),
			log.String("ip", ctx.RemoteIP().String()),
			log.Any("status", ctx.Response.Header.StatusCode()),
		)
	}
}
