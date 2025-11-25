package bootstrap

import (
	"fmt"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
)

func NewMongoClient(env *Env, l log.Logger) mongodb.Client {
	url := fmt.Sprintf("mongodb://%s:%s@%s:%s", env.MongoUser, env.MongoPass, env.MongoHost, env.MongoPort)
	mongoClient, err := mongodb.NewClient(url)
	if err != nil {
		l.Fatal("connection mongodb failed", log.Error("error", err))
	}

	l.Info("success connection mongodb estabilished")

	return mongoClient
}
