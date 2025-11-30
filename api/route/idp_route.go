package route

import (
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/controller"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/middleware"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/crypto"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/pqsql"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/aesx"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/hmacx"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/repository"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/usecase"
	"github.com/gin-gonic/gin"
)

func NewIdpRoute(env *bootstrap.Env, timeout time.Duration, db pqsql.Client, mongodb mongodb.Database, rdb redis.Client, l log.Logger, crypto crypto.Crypto, aesx aesx.Aesx, hmacx hmacx.Hmacx, group *gin.RouterGroup) {
	idGroup := group.Group("/idp")

	tenantMiddleware := middleware.NewTenantMiddleware(&middleware.TenantMiddlewareConfig{
		Cache:   rdb.Database(),
		MongoDB: mongodb,
		ErrorHandler: func(ctx *gin.Context) {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "unauthorized x-client-id or x-secret-key"})
		},
	})
	ssoAuthMiddleware := middleware.NewSSOAuthMiddleware(env)

	ssoStateRepository := repository.NewSsoStateRepository(rdb.Database())
	applicationRepository := repository.NewApplicationRepository(mongodb)
	userRepository := repository.NewUserRepository(mongodb, aesx, hmacx)
	ssoAuthRepository := repository.NewSsoAuthRepository(rdb.Database())

	idpController := &controller.IdpController{
		IdpUsecase: usecase.NewIdpUsecase(ssoStateRepository, applicationRepository, userRepository, ssoAuthRepository, env),
	}

	idGroup.GET("/google/pre-login", tenantMiddleware.Middleware(), idpController.GooglePreLogin)
	idGroup.GET("/google/login", idpController.GoogleLogin)
	idGroup.GET("/google/callback", idpController.GoogleCallback)
	idGroup.GET("/token", tenantMiddleware.Middleware(), idpController.GetToken)
	idGroup.GET("/user-profile", tenantMiddleware.Middleware(), ssoAuthMiddleware.Middleware(), idpController.GetUserProfile)
}
