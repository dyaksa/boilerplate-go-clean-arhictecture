package bootstrap

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/crypto"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/kafka"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/pqsql"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/aesx"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/hmacx"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log/logrus"
	"github.com/gin-gonic/gin"
	"github.com/valyala/fasthttp"
)

type Application struct {
	Env      *Env
	Router   *gin.Engine
	Log      log.Logger
	Postgres pqsql.Client
	Crypto   crypto.Crypto
	Redis    redis.Client
	Producer kafka.Producer
	Mongo    mongodb.Client
	Aesx     aesx.Aesx
	Hmacx    hmacx.Hmacx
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
	app.Mongo = NewMongoClient(app.Env, app.Log)
	app.Aesx = NewAESX(app.Env)
	app.Hmacx = NewHMACX(app.Env)

	if sp, err := NewKafkaSyncProducer(app.Env, app.Log); err != nil {
		app.Log.Warn("failed to init kafka sync producer", log.Error("error", err))
	} else {
		app.Producer = kafka.NewSaramaProducer(sp, app.Log)
		app.Log.Info("success init kafka producer")
	}

	return app
}

func (app *Application) CloseConnection(ctx context.Context) {
	if err := app.Producer.Close(); err != nil {
		app.Log.Warn("failed to close kafka producer", log.Error("error", err))
	} else {
		app.Log.Info("kafka producer closed")
	}

	if err := app.Mongo.Disconnect(ctx); err != nil {
		app.Log.Warn("failed to close mongo client", log.Error("error", err))
	} else {
		app.Log.Info("mongo client closed")
	}
	CloseConnection(app.Postgres, app.Log)
}

func (app *Application) WrapHandler(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		next(ctx)
		app.Log.Info("request",
			log.String("path", string(ctx.Path())),
			log.String("method", string(ctx.Method())),
			log.String("ip", ctx.RemoteIP().String()),
			log.Any("status", ctx.Response.Header.StatusCode()),
		)
	}
}
