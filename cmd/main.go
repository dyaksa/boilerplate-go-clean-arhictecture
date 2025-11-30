package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/middleware"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/route"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
)

func main() {
	ctx := context.Background()
	app := bootstrap.App(ctx)

	defer app.CloseConnection(ctx)

	env := app.Env
	router := app.Router
	l := app.Log
	db := app.Postgres
	mongodb := app.Mongo
	crypto := app.Crypto
	rdb := app.Redis
	aesx := app.Aesx
	hmacx := app.Hmacx

	timeout := time.Duration(env.ContextTimeout) * time.Second

	router.Use(middleware.ErrorMiddleware())
	route.Setup(env, timeout, db, rdb, mongodb.Database(app.Env.MongoDB), l, crypto, aesx, hmacx, router)
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", env.Port),
		Handler: router,
	}

	l.Info("server running is running ", log.String("PORT : ", env.Port))

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			l.Error("failed to start server", log.Error("error", err))
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	l.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		l.Info("server Shutdown : ", log.Error("err", err))
	}

	l.Info("server exiting")

}
