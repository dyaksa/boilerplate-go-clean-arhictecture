package domain

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/null"
	"github.com/google/uuid"
)

type TenantStatus string

const (
	TenantStatusActive    TenantStatus = "active"
	TenantStatusInactive  TenantStatus = "inactive"
	TenantStatusSuspended TenantStatus = "suspended"
)

type Tenant struct {
	ID          uuid.UUID     `bson:"_id"`
	Name        string        `bson:"name"`
	Description string        `bson:"description"`
	Status      TenantStatus  `bson:"status"`
	CreatedAt   null.NullTime `bson:"created_at"`
	UpdatedAt   null.NullTime `bson:"updated_at"`
}

type TenantRepository interface {
	CreateTenant(ctx context.Context, tenant *Tenant) error
	GetAllTenants(ctx context.Context) ([]*Tenant, error)
	GetTenantByID(ctx context.Context, tenantID string) (*Tenant, error)
}

type TenantUsecase interface {
	CreateTenant(ctx context.Context, tenant *presenter.CreateTenantRequest) error
	GetAllTenants(ctx context.Context) ([]*presenter.TenantResponseFormatter, error)
}
