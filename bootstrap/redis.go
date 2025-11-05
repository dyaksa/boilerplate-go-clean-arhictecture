package bootstrap

import (
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
)

func NewRedisClient(env *Env, l log.Logger) redis.Client {
	rdb, err := redis.NewClient(env.Username, env.Password, env.RedisHosts)
	if err != nil {
		l.Fatal("error connection redis", log.Error("error : ", err))
	}

	l.Info("connection redis estabilished")

	return rdb
}
