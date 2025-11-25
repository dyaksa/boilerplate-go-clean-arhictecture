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

func NewProviderRoute(env *bootstrap.Env, timeout time.Duration, mongodb mongodb.Database, rdb redis.Client, l log.Logger, crypto crypto.Crypto, group *gin.RouterGroup) {
	providerGroup := group.Group("/providers")

	providerRepository := repository.NewProviderRepository(mongodb)
	providerUsecase := usecase.NewProviderUsecase(providerRepository)
	providerController := &controller.ProviderController{
		ProviderUsecase: providerUsecase,
	}

	providerGroup.GET("/", providerController.GetAllProviders)
	providerGroup.POST("/", providerController.CreateProvider)
}
