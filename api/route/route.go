package route

import (
	"github.com/dyaksa/boilerplate-go-clean-architecture/api/controller"
	"github.com/gin-gonic/gin"
)

// Setup takes controllers, not infrastructure. The database client, crypto
// primitive and config struct are no longer reachable from the delivery layer,
// so a handler cannot bypass the use case.
func Setup(lc *controller.LoginController, r *gin.Engine) {
	publicGroup := r.Group("/api")

	NewUserRoute(lc, publicGroup)
}
