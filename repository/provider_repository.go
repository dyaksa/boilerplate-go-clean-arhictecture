package repository

import (
	"context"
	"errors"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/errtax"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var providerCollection = "providers"

type providerRepository struct {
	mongodb mongodb.Database
}

func (p *providerRepository) ProviderIsActive(ctx context.Context, code string) (bool, error) {
	var provider domain.Provider
	result := p.mongodb.Collection(providerCollection).FindOne(ctx, bson.M{"code": code})
	err := result.Decode(&provider)

	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return false, errtax.New(errtax.NOT_FOUND, "provider not found")
	case err != nil:
		return false, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return provider.Status, nil
}

func (p *providerRepository) CreateProvider(ctx context.Context, provider *domain.Provider) error {
	_, err := p.mongodb.Collection(providerCollection).InsertOne(ctx, &provider)
	if err != nil {
		return errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return nil
}

func (p *providerRepository) GetAllProviders(ctx context.Context, filter bson.M) ([]*domain.Provider, error) {
	cursor, err := p.mongodb.Collection(providerCollection).Find(ctx, filter)
	if err != nil {
		return nil, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	var providers []*domain.Provider
	if err := cursor.All(ctx, &providers); err != nil {
		return nil, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return providers, nil
}

func (p *providerRepository) GetProviderByCode(ctx context.Context, code string) (*domain.Provider, error) {
	var provider domain.Provider
	result := p.mongodb.Collection(providerCollection).FindOne(ctx, bson.M{"code": code})
	err := result.Decode(&provider)

	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, errtax.New(errtax.NOT_FOUND, "provider not found")
	case err != nil:
		return nil, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return &provider, nil
}

func (p *providerRepository) GetProviderByID(ctx context.Context, id string) (*domain.Provider, error) {
	var provider domain.Provider
	result := p.mongodb.Collection(providerCollection).FindOne(ctx, bson.M{"id": uuid.MustParse(id)})
	err := result.Decode(&provider)

	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, errtax.New(errtax.NOT_FOUND, "provider not found")
	case err != nil:
		return nil, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return &provider, nil
}

func NewProviderRepository(mongodb mongodb.Database) domain.ProviderRepository {
	return &providerRepository{mongodb: mongodb}
}
