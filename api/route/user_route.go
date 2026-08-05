package route

import (
	"github.com/dyaksa/boilerplate-go-clean-architecture/api/controller"
	"github.com/gin-gonic/gin"
)

func NewUserRoute(lc *controller.LoginController, group *gin.RouterGroup) {
	group.POST("/login", lc.Login)
}
