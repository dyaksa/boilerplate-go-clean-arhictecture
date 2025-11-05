package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/route"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
)

func main() {
	ctx := context.Background()
	app := bootstrap.App(ctx)

	defer app.CloseConnection()

	env := app.Env
	router := app.Router
	l := app.Log
	db := app.Postgres
	crypto := app.Crypto

	timeout := time.Duration(env.ContextTimeout) * time.Second

	route.Setup(env, timeout, db, l, crypto, router)

	server := &http.Server{
		Addr:    env.Port,
		Handler: router.Handler(),
	}

	l.Info("server running on port : ", log.String("PORT : ", env.Port))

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
