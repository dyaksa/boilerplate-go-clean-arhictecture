package controller

import (
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/errtax"
	"github.com/gin-gonic/gin"
)

type ApplicationController struct {
	ApplicationUsecase domain.ApplicationUsecase
}

func (c *ApplicationController) CreateApplication(ctx *gin.Context) {
	var body presenter.CreateApplicationRequest
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := c.ApplicationUsecase.CreateApplication(ctx.Request.Context(), &body); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(201, gin.H{"message": "application created successfully"})
}

func (c *ApplicationController) RegenerateClientSecret(ctx *gin.Context) {
	appID := ctx.Param("application_id")
	newSecret, err := c.ApplicationUsecase.RegenerateClientSecret(ctx.Request.Context(), appID)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{
		"message":           "client secret regenerated successfully",
		"new_client_secret": newSecret,
	})
}

func (c *ApplicationController) GetAllApplications(ctx *gin.Context) {
	var query presenter.QueryGetAllApplication
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
	}

	apps, err := c.ApplicationUsecase.GetAllApplications(ctx.Request.Context(), query)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{
		"data": apps,
	})
}

func (c *ApplicationController) AssignProviderToApplication(ctx *gin.Context) {
	var body presenter.AssignProviderToApplicationRequest
	if err := ctx.ShouldBindJSON(&body); err != nil {
		errtax.Return(errtax.E(errtax.BAD_REQUEST, "invalid request body", err))
	}

	if err := c.ApplicationUsecase.AssignProviderToApplication(ctx.Request.Context(), &body); err != nil {
		errtax.Return(err)
	}

	ctx.JSON(200, gin.H{"message": "provider assigned to application successfully"})
}
