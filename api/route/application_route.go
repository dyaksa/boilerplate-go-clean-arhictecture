package route

import (
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/controller"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/crypto"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/repository"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/usecase"
	"github.com/gin-gonic/gin"
)

func NewApplicationRoute(env *bootstrap.Env, timeout time.Duration, mongodb mongodb.Database, rdb redis.Client, l log.Logger, crypto crypto.Crypto, group *gin.RouterGroup) {
	applicationGroup := group.Group("/applications")

	applicationRepository := repository.NewApplicationRepository(mongodb)
	tenantRepository := repository.NewTenantRepository(mongodb)
	providerRepository := repository.NewProviderRepository(mongodb)
	applicationUsecase := usecase.NewApplicationUsecase(applicationRepository, tenantRepository, providerRepository)

	applicatonController := &controller.ApplicationController{
		ApplicationUsecase: applicationUsecase,
	}

	applicationGroup.GET("/", applicatonController.GetAllApplications)
	applicationGroup.POST("/", applicatonController.CreateApplication)
	applicationGroup.POST("/regenerate/:application_id", applicatonController.RegenerateClientSecret)
	applicationGroup.POST("/assign-provider", applicatonController.AssignProviderToApplication)
}
