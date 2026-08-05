package bootstrap

import (
	"time"

	"github.com/dyaksa/boilerplate-go-clean-architecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-architecture/infrastructure/crypto"
	"github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log"
	"github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log/logrus"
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

// NewTokenConfig moves the signing material out of Env and into a domain type,
// so the use case layer never imports this package.
func NewTokenConfig(env *Env) domain.TokenConfig {
	return domain.TokenConfig{
		AccessSecret:      env.AccessTokenSecret,
		RefreshSecret:     env.RefreshTokenSecret,
		AccessExpiryHour:  env.AccessTokenExpiryHour,
		RefreshExpiryHour: env.RefreshTokenExpiryHour,
	}
}

// NewHasher narrows the full crypto client down to the single method the use
// case depends on.
func NewHasher(c crypto.Crypto) domain.Hasher {
	return c
}
