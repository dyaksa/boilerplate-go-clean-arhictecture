package controller

import (
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/errtax"
	"github.com/gin-gonic/gin"
)

type ProviderController struct {
	ProviderUsecase domain.ProviderUsecase
}

func (pc *ProviderController) CreateProvider(ctx *gin.Context) {
	var body presenter.CreateProviderRequest
	if err := ctx.ShouldBindJSON(&body); err != nil {
		errtax.Return(errtax.E(errtax.BAD_REQUEST, "invalid request body", err))
	}

	if err := pc.ProviderUsecase.CreateProvider(ctx.Request.Context(), &body); err != nil {
		errtax.Return(err)
	}

	ctx.JSON(201, gin.H{"message": "provider created successfully"})
}

func (pc *ProviderController) GetAllProviders(ctx *gin.Context) {
	var queryParams presenter.QueryGetAllProvider
	if err := ctx.ShouldBindQuery(&queryParams); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	providers, err := pc.ProviderUsecase.GetAllProviders(ctx.Request.Context(), queryParams)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{
		"data": providers,
	})
}
