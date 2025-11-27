package controller

import (
	"net/http"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/errtax"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/response"
	"github.com/gin-gonic/gin"
)

type ApplicationController struct {
	ApplicationUsecase domain.ApplicationUsecase
}

func (c *ApplicationController) CreateApplication(ctx *gin.Context) {
	var body presenter.CreateApplicationRequest
	if err := ctx.ShouldBindJSON(&body); err != nil {
		errtax.Return(errtax.E(errtax.BAD_REQUEST, "invalid request body", err))
	}

	if err := c.ApplicationUsecase.CreateApplication(ctx.Request.Context(), &body); err != nil {
		errtax.Return(err)
	}

	response.NewResponseBuilder(ctx).SendSuccess(ctx, http.StatusCreated, "Application created successfully", nil)
}

func (c *ApplicationController) RegenerateClientSecret(ctx *gin.Context) {
	appID := ctx.Param("application_id")
	newSecret, err := c.ApplicationUsecase.RegenerateClientSecret(ctx.Request.Context(), appID)
	if err != nil {
		errtax.Return(err)
	}

	response.NewResponseBuilder(ctx).SendSuccess(ctx, http.StatusOK, "Client secret regenerated successfully", gin.H{
		"new_client_secret": newSecret,
	})
}

func (c *ApplicationController) GetAllApplications(ctx *gin.Context) {
	var query presenter.QueryGetAllApplication
	if err := ctx.ShouldBindQuery(&query); err != nil {
		errtax.Return(errtax.E(errtax.BAD_REQUEST, "invalid body json", err))
	}

	apps, metadata, err := c.ApplicationUsecase.GetAllApplicationsPaginated(ctx.Request.Context(), query)
	if err != nil {
		errtax.Return(err)
	}

	response.NewResponseBuilder(ctx).SendPaginated(ctx, http.StatusOK, "retrieved applications successfully", apps, metadata)
}

func (c *ApplicationController) AssignProviderToApplication(ctx *gin.Context) {
	var body presenter.AssignProviderToApplicationRequest
	if err := ctx.ShouldBindJSON(&body); err != nil {
		errtax.Return(errtax.E(errtax.BAD_REQUEST, "invalid request body", err))
	}

	if err := c.ApplicationUsecase.AssignProviderToApplication(ctx.Request.Context(), &body); err != nil {
		errtax.Return(err)
	}

	response.NewResponseBuilder(ctx).SendSuccess(ctx, http.StatusOK, "assign provider successfully", nil)
}
