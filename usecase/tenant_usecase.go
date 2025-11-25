package usecase

import (
	"context"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/null"
	"github.com/google/uuid"
)

type tenantUsecase struct {
	tenantRepository domain.TenantRepository
}

func (t *tenantUsecase) GetAllTenants(ctx context.Context) ([]*presenter.TenantResponseFormatter, error) {
	tenants, err := t.tenantRepository.GetAllTenants(ctx)
	if err != nil {
		return nil, err
	}

	var formattedTenants []*presenter.TenantResponseFormatter
	for _, tenant := range tenants {
		formattedTenant := &presenter.TenantResponseFormatter{
			ID:          tenant.ID.String(),
			Name:        tenant.Name,
			Description: tenant.Description,
			Status:      string(tenant.Status),
			CreatedAt:   tenant.CreatedAt.Time.String(),
			UpdatedAt:   tenant.UpdatedAt.Time.String(),
		}
		formattedTenants = append(formattedTenants, formattedTenant)
	}
	return formattedTenants, nil
}

func (t *tenantUsecase) CreateTenant(ctx context.Context, tenant *presenter.CreateTenantRequest) error {
	newTenant := &domain.Tenant{
		ID:          uuid.New(),
		Name:        tenant.Name,
		Description: tenant.Description,
		Status:      domain.TenantStatusActive,
		CreatedAt: null.NullTime{
			Valid: true,
			Time:  time.Now(),
		},
		UpdatedAt: null.NullTime{
			Valid: false,
			Time:  time.Time{},
		},
	}
	return t.tenantRepository.CreateTenant(ctx, newTenant)
}

func NewTenantUsecase(tenantRepo domain.TenantRepository) domain.TenantUsecase {
	return &tenantUsecase{
		tenantRepository: tenantRepo,
	}
}
