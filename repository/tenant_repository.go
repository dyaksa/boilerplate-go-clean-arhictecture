package repository

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/google/uuid"
)

const tenantCollection = "tenants"

type tenantRepository struct {
	mongo mongodb.Database
}

func (t *tenantRepository) GetTenantByID(ctx context.Context, tenantID string) (*domain.Tenant, error) {
	var tenant domain.Tenant
	result := t.mongo.Collection(tenantCollection).FindOne(ctx, map[string]interface{}{"_id": uuid.MustParse(tenantID)})
	if err := result.Decode(&tenant); err != nil {
		return nil, err
	}

	return &tenant, nil
}

func (t *tenantRepository) GetAllTenants(ctx context.Context) ([]*domain.Tenant, error) {
	cursor, err := t.mongo.Collection(tenantCollection).Find(ctx, map[string]interface{}{})
	if err != nil {
		return nil, err
	}

	var tenants []*domain.Tenant
	if err := cursor.All(ctx, &tenants); err != nil {
		return nil, err
	}
	return tenants, nil
}

func (t *tenantRepository) CreateTenant(ctx context.Context, tenant *domain.Tenant) error {
	_, err := t.mongo.Collection(tenantCollection).InsertOne(ctx, tenant)
	return err
}

func NewTenantRepository(mongo mongodb.Database) domain.TenantRepository {
	return &tenantRepository{
		mongo: mongo,
	}
}
