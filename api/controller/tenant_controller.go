package controller

import (
	"net/http"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/gin-gonic/gin"
)

type TenantController struct {
	TenantUsecase domain.TenantUsecase
}

func (tc *TenantController) CreateTenant(ctx *gin.Context) {
	var body presenter.CreateTenantRequest
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.AbortWithStatusJSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := tc.TenantUsecase.CreateTenant(ctx.Request.Context(), &body); err != nil {
		ctx.AbortWithStatusJSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "tenant created successfully"})
}

func (tc *TenantController) GetAllTenants(ctx *gin.Context) {
	tenants, err := tc.TenantUsecase.GetAllTenants(ctx.Request.Context())
	if err != nil {
		ctx.AbortWithStatusJSON(500, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, tenants)
}
