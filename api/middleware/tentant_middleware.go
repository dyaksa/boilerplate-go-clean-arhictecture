package middleware

import (
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/application/query"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/password"
	"github.com/gin-gonic/gin"
)

type TenantMiddlewareConfig struct {
	QueryHandler query.GetApplicationByClientIDQuery
	ErrorHandler func(ctx *gin.Context)
}

func TenantMiddleware(config *TenantMiddlewareConfig) gin.HandlerFunc {
	if config == nil {
		config = &TenantMiddlewareConfig{}
	}

	if config.ErrorHandler == nil {
		config.ErrorHandler = func(ctx *gin.Context) {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "unauthorized x-client-id or x-secret-key"})
		}
	}

	if config.QueryHandler == nil {
		panic("query handler is required for TenantMiddleware")
	}

	return func(ctx *gin.Context) {
		clientId := ctx.GetHeader("X-Client-ID")
		secretKey := ctx.GetHeader("X-Secret-Key")

		if clientId == "" || secretKey == "" {
			config.ErrorHandler(ctx)
			return
		}

		app, err := config.QueryHandler.Handle(ctx.Request.Context(), clientId)
		if err != nil {
			config.ErrorHandler(ctx)
			return
		}

		if app == nil {
			config.ErrorHandler(ctx)
			return
		}

		if ok := password.ComparePassword(app.ClientSecretHash, secretKey); !ok {
			config.ErrorHandler(ctx)
			return
		}

		ctx.Set("tenant_id", app.TenantID.String())
		ctx.Set("application_id", app.ID.String())

		ctx.Next()
	}
}
