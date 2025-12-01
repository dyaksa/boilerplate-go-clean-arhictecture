package middleware

import (
	"strings"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/tokenutils"
	"github.com/gin-gonic/gin"
)

// type ssoAuthMiddleware struct {
// 	env *bootstrap.Env
// }

// func NewSSOAuthMiddleware(env *bootstrap.Env) *ssoAuthMiddleware {
// 	return &ssoAuthMiddleware{
// 		env: env,
// 	}
// }

type SSOAuthMiddlewareConfig struct {
	Env *bootstrap.Env
}

func SSOAuthMiddleware(config *SSOAuthMiddlewareConfig) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tenantID := ctx.GetString("tenant_id")
		applicationID := ctx.GetString("application_id")

		if tenantID == "" || applicationID == "" {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "missing tenant_id or application_id"})
			return
		}

		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "missing authorization header"})
			return
		}

		header := strings.Split(authHeader, " ")
		if len(header) != 2 || strings.ToLower(header[0]) != "bearer" {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "invalid authorization header format"})
			return
		}

		tokenString := header[1]
		ok, err := tokenutils.IsAuthorized(tokenString, config.Env.JWTAccessTokenSecret)
		if err != nil || !ok {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}

		claims, err := tokenutils.ExtractClaims(tokenString, config.Env.JWTAccessTokenSecret)
		if err != nil {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}

		if claims.TenantID != tenantID || claims.ApplicationID != applicationID {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "unauthorized for this tenant or application"})
			return
		}

		if claims.Issuer != config.Env.AppName {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "invalid token issuer"})
			return
		}

		if claims.Subject == "" {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "invalid token subject"})
			return
		}

		ctx.Set("user_id", claims.Subject)
		ctx.Next()
	}
}
