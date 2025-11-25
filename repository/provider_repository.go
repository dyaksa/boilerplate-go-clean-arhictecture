package repository

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var providerCollection = "providers"

type providerRepository struct {
	mongodb mongodb.Database
}

func (p *providerRepository) CreateProvider(ctx context.Context, provider *domain.Providers) error {
	_, err := p.mongodb.Collection(providerCollection).InsertOne(ctx, &provider)
	if err != nil {
		return err
	}

	return nil
}

func (p *providerRepository) GetAllProviders(ctx context.Context, filter bson.M) ([]*domain.Providers, error) {
	cursor, err := p.mongodb.Collection(providerCollection).Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	var providers []*domain.Providers
	if err := cursor.All(ctx, &providers); err != nil {
		return nil, err
	}

	return providers, nil
}

func (p *providerRepository) GetProviderByCode(ctx context.Context, code string) (*domain.Providers, error) {
	var provider domain.Providers
	result := p.mongodb.Collection(providerCollection).FindOne(ctx, bson.M{"code": code})
	if err := result.Decode(&provider); err != nil {
		return nil, err
	}
	return &provider, nil
}

func (p *providerRepository) GetProviderByID(ctx context.Context, id string) (*domain.Providers, error) {
	var provider domain.Providers
	result := p.mongodb.Collection(providerCollection).FindOne(ctx, bson.M{"id": uuid.MustParse(id)})
	if err := result.Decode(&provider); err != nil {
		return nil, err
	}

	return &provider, nil
}

func NewProviderRepository(mongodb mongodb.Database) domain.ProviderRepository {
	return &providerRepository{mongodb: mongodb}
}
