package route

import (
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/crypto"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/pqsql"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/aesx"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/hmacx"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/log"
	"github.com/gin-gonic/gin"
)

func Setup(
	env *bootstrap.Env,
	timeout time.Duration,
	db pqsql.Client,
	rdb redis.Client,
	mongodb mongodb.Database,
	l log.Logger,
	crypto crypto.Crypto,
	aesx aesx.Aesx,
	hmacx hmacx.Hmacx,
	r *gin.Engine,
) {
	publicGroup := r.Group("/api")

	NewUserRoute(env, timeout, db, l, crypto, publicGroup)
	NewIdpRoute(env, timeout, db, mongodb, rdb, l, crypto, aesx, hmacx, publicGroup)
	NewTenantRoute(env, timeout, mongodb, l, crypto, publicGroup)
	NewApplicationRoute(env, timeout, mongodb, rdb, l, crypto, publicGroup)
	NewProviderRoute(env, timeout, mongodb, rdb, l, crypto, publicGroup)
}
