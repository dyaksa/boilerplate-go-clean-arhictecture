package route

import (
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/controller"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/crypto"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/repository"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/usecase"
	"github.com/gin-gonic/gin"
)

func NewTenantRoute(env *bootstrap.Env, timeout time.Duration, mongodb mongodb.Database, l log.Logger, crypto crypto.Crypto, group *gin.RouterGroup) {
	tenantGroup := group.Group("/tenants")

	tenantRepository := repository.NewTenantRepository(mongodb)
	tenantUsecase := usecase.NewTenantUsecase(tenantRepository)
	tenantController := &controller.TenantController{
		TenantUsecase: tenantUsecase,
	}

	tenantGroup.POST("/", tenantController.CreateTenant)
	tenantGroup.GET("/", tenantController.GetAllTenants)
}
