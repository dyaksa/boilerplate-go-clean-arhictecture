package query

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
	redisv9 "github.com/redis/go-redis/v9"
)

type GetApplicationByClientIDQuery interface {
	Handle(ctx context.Context, clientID string) (*domain.Application, error)
}

type GetApplicationByCliientIDHandler struct {
	mongodb mongodb.Database
	rdb     redis.Database
}

func (g *GetApplicationByCliientIDHandler) Handle(ctx context.Context, clientID string) (*domain.Application, error) {
	var (
		application *domain.Application
		err         error
	)
	application, err = g.getTenantCacheKey(ctx, clientID)
	if err != nil {
		return nil, err
	}

	if application == nil {
		application, err = g.getTenantByClientID(ctx, clientID)
		if err != nil {
			return nil, err
		}

		if err := g.setTenantCacheKey(ctx, clientID, application); err != nil {
			return nil, err
		}
	}
	return application, nil
}

func (g *GetApplicationByCliientIDHandler) getTenantCacheKey(ctx context.Context, clientID string) (*domain.Application, error) {
	cacheKey := "tenant_app:" + clientID
	var app = new(domain.Application)
	cacheData, err := g.rdb.Get(ctx, cacheKey)
	switch {
	case errors.Is(err, redisv9.Nil):
		return nil, nil
	case err != nil:
		return nil, err
	}

	if err := json.Unmarshal([]byte(cacheData), app); err != nil {
		return nil, err
	}

	return app, nil
}

func (g *GetApplicationByCliientIDHandler) setTenantCacheKey(ctx context.Context, clientID string, app *domain.Application) error {
	cacheKey := "tenant_app:" + clientID
	bytes, err := json.Marshal(app)
	if err != nil {
		return err
	}

	_, err = g.rdb.Set(ctx, cacheKey, bytes, 5*time.Minute)
	if err != nil {
		return err
	}

	return nil
}

func (g *GetApplicationByCliientIDHandler) getTenantByClientID(ctx context.Context, clientID string) (*domain.Application, error) {
	var application domain.Application
	result := g.mongodb.Collection("applications").FindOne(ctx, map[string]interface{}{"client_id": clientID})
	if err := result.Decode(&application); err != nil {
		return nil, err
	}

	return &application, nil
}

func NewGetApplicationByClientIDQuery(mongodb mongodb.Database, rdb redis.Database) GetApplicationByClientIDQuery {
	return &GetApplicationByCliientIDHandler{
		mongodb: mongodb,
		rdb:     rdb,
	}
}
