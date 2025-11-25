package controller

import (
	"context"
	"net/http"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/gin-gonic/gin"
)

type IdpController struct {
	IdpUsecase domain.IdpUsecase
}

func (ic *IdpController) GooglePreLogin(ctx *gin.Context) {
	tenantApplication := presenter.TenantApplication{
		TenantID:      ctx.GetString("tenant_id"),
		ApplicationID: ctx.GetString("application_id"),
	}

	response, err := ic.IdpUsecase.GooglePreLogin(context.Background(), tenantApplication)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (ic *IdpController) GoogleLogin(ctx *gin.Context) {
	var queryParams presenter.GoogleLoginQueryParams
	if err := ctx.ShouldBindQuery(&queryParams); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	responseURL, err := ic.IdpUsecase.GoogleLogin(context.Background(), queryParams)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.Redirect(http.StatusTemporaryRedirect, responseURL)
}

func (ic *IdpController) GoogleCallback(ctx *gin.Context) {
	var queryParams presenter.GoogleCallbackResponse
	if err := ctx.ShouldBindQuery(&queryParams); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := ic.IdpUsecase.GoogleCallback(context.Background(), queryParams)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}
