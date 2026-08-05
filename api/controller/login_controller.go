package controller

import (
	"errors"
	"net/http"

	"github.com/dyaksa/boilerplate-go-clean-architecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log"
	"github.com/dyaksa/boilerplate-go-clean-architecture/pkg/response"
	"github.com/gin-gonic/gin"
)

// LoginController is the delivery layer. It depends only on the use case
// interface: no database client, no config struct, no crypto primitive.
type LoginController struct {
	loginUsecase domain.LoginUsecase
	log          log.Logger
}

func NewLoginController(lu domain.LoginUsecase, l log.Logger) *LoginController {
	return &LoginController{
		loginUsecase: lu,
		log:          l,
	}
}

func (lc *LoginController) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Send("invalid request body", "error").WithDetails(err.Error()))
		return
	}

	res, err := lc.loginUsecase.Login(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, response.Send(err.Error(), "error"))
			return
		}

		// Internal failures are logged with detail but never echoed to the
		// client.
		lc.log.Error("login failed", log.Error("error", err))
		c.JSON(http.StatusInternalServerError, response.Send("internal server error", "error"))
		return
	}

	c.JSON(http.StatusOK, response.Send("login success", "success").WithData(res))
}
