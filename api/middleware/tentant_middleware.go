package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/password"
	"github.com/gin-gonic/gin"
	redisv9 "github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type TenantMiddlewareConfig struct {
	Cache        redis.Database
	MongoDB      mongodb.Database
	ErrorHandler func(ctx *gin.Context)
}

type tenantMiddleware struct {
	cache        redis.Database
	mongodb      mongodb.Database
	errorHandler func(ctx *gin.Context)
}

func NewTenantMiddleware(config *TenantMiddlewareConfig) *tenantMiddleware {
	if config == nil {
		config = &TenantMiddlewareConfig{}
	}

	if config.Cache == nil {
		panic("redis database is required for TenantMiddleware")
	}

	if config.MongoDB == nil {
		panic("mongodb database is required for TenantMiddleware")
	}

	if config.ErrorHandler == nil {
		config.ErrorHandler = func(ctx *gin.Context) {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "unauthorized x-client-id or x-secret-key"})
		}
	}

	return &tenantMiddleware{
		cache:        config.Cache,
		mongodb:      config.MongoDB,
		errorHandler: config.ErrorHandler,
	}
}

func (m *tenantMiddleware) Middleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		clientId := ctx.GetHeader("X-Client-ID")
		secretKey := ctx.GetHeader("X-Secret-Key")

		if clientId == "" || secretKey == "" {
			m.errorHandler(ctx)
			return
		}

		app, err := getTenantCacheKey(ctx.Request.Context(), clientId, m.cache)
		if err != nil {
			m.errorHandler(ctx)
			return
		}

		if app == nil {
			dbTenantApp, err := getTenantByClientID(ctx, clientId, m.mongodb)
			switch {
			case errors.Is(err, mongo.ErrNoDocuments):
				m.errorHandler(ctx)
				return
			case err != nil:
				m.errorHandler(ctx)
				return
			}

			if err := setTenantCacheKey(ctx.Request.Context(), clientId, dbTenantApp, m.cache); err != nil {
				m.errorHandler(ctx)
				return
			}

			app = dbTenantApp
		}

		if ok := password.ComparePassword(app.ClientSecretHash, secretKey); !ok {
			m.errorHandler(ctx)
			return
		}

		ctx.Set("tenant_id", app.TenantID.String())
		ctx.Set("application_id", app.ID.String())

		ctx.Next()
	}
}

func getTenantCacheKey(ctx context.Context, clientID string, rdb redis.Database) (*domain.Application, error) {
	cacheKey := "tenant_app:" + clientID
	var app = new(domain.Application)
	cacheData, err := rdb.Get(ctx, cacheKey)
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

func setTenantCacheKey(ctx context.Context, clientID string, app *domain.Application, rdb redis.Database) error {
	cacheKey := "tenant_app:" + clientID
	bytes, err := json.Marshal(app)
	if err != nil {
		return err
	}

	_, err = rdb.Set(ctx, cacheKey, bytes, 5*time.Minute)
	if err != nil {
		return err
	}

	return nil
}

func getTenantByClientID(ctx context.Context, clientID string, mongodb mongodb.Database) (*domain.Application, error) {
	var application domain.Application
	result := mongodb.Collection("applications").FindOne(ctx, map[string]interface{}{"client_id": clientID})
	if err := result.Decode(&application); err != nil {
		return nil, err
	}

	return &application, nil
}
