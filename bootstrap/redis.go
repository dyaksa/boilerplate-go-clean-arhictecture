package bootstrap

import (
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
)

func NewRedisClient(env *Env, l log.Logger) redis.Client {
	rdb, err := redis.NewClient(&redis.Config{
		Addrs:    env.REDIS_HOSTS,
		Username: env.REDIS_USERNAME,
		Password: env.REDIS_PASSWORD,
		DB:       env.REDIS_DB,
	})
	if err != nil {
		l.Error("error connection redis", log.Error("err : ", err))
	}

	l.Info("success establsihed redis connection")

	return rdb
}
