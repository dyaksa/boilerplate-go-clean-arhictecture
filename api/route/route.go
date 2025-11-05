package route

import (
	"net/http"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/crypto"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/pqsql"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/gin-gonic/gin"
)

func Setup(env *bootstrap.Env, timeout time.Duration, db pqsql.Client, l log.Logger, crypto crypto.Crypto, r *gin.Engine) {
	publicGroup := r.Group("/api")

	publicGroup.GET("check-health", func(ctx *gin.Context) {
		time.Sleep(10 * time.Second)
		ctx.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	NewUserRoute(env, timeout, db, l, crypto, publicGroup)
}
