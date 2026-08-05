package bootstrap

import (
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log/logrus"
)

func NewLogger() (log.Logger, error) {
	return logrus.New(
		logrus.WithLevel("info"),
		logrus.WithJSONFormatter(),
	)
}

func NewContextTimeout(env *Env) time.Duration {
	return time.Duration(env.ContextTimeout) * time.Second
}
