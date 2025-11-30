package controller

import (
	"context"
	"net/http"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/errtax"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/response"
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

	result, err := ic.IdpUsecase.GooglePreLogin(context.Background(), tenantApplication)
	if err != nil {
		errtax.Return(err)
	}

	response.NewResponseBuilder(ctx).SendSuccess(ctx, http.StatusOK, "retrieved pre login url", result)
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

	redirectURI, err := ic.IdpUsecase.GoogleCallback(context.Background(), queryParams)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.Redirect(http.StatusTemporaryRedirect, redirectURI)
}

func (ic *IdpController) GetToken(ctx *gin.Context) {
	var queryParams presenter.GetTokenRequest
	queryParams.ApplicationID = ctx.GetString("application_id")
	queryParams.TenantID = ctx.GetString("tenant_id")

	if err := ctx.ShouldBindQuery(&queryParams); err != nil {
		errtax.Return(errtax.E(errtax.BAD_REQUEST, "invalid query params", err))
	}

	result, err := ic.IdpUsecase.GetToken(context.Background(), queryParams)
	if err != nil {
		errtax.Return(err)
	}

	response.NewResponseBuilder(ctx).SendSuccess(ctx, http.StatusOK, "retrieved token successfully", result)
}

func (ic *IdpController) GetUserProfile(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	result, err := ic.IdpUsecase.GetUserProfile(context.Background(), userID)
	if err != nil {
		errtax.Return(err)
	}

	response.NewResponseBuilder(ctx).SendSuccess(ctx, http.StatusOK, "retrieved user profile successfully", result)
}
