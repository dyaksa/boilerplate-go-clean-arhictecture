package bootstrap

import (
	"context"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-architecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-architecture/infrastructure/crypto"
	"github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log"
	zaplog "github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log/zap"
	"go.uber.org/fx"
	uberzap "go.uber.org/zap"
)

func NewLogger(lifecycle fx.Lifecycle) (*uberzap.Logger, log.Logger, error) {
	logger, err := uberzap.NewProduction()
	if err != nil {
		return nil, nil, err
	}

	lifecycle.Append(fx.Hook{OnStop: func(context.Context) error {
		// ponytail: stderr Sync can return EINVAL; propagate errors if outputs become file-backed.
		_ = logger.Sync()
		return nil
	}})

	return logger, zaplog.New(logger), nil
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
