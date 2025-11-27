package repository

import (
	"context"
	"errors"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/errtax"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/pagination"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var applicationCollection = "applications"

type applicationRepository struct {
	mongodb mongodb.Database
}

func (a *applicationRepository) FindOneProviderActiveInApplication(ctx context.Context, appID string, providerCode string) (bool, error) {
	var application domain.Application
	filter := bson.M{
		"_id": uuid.MustParse(appID),
		"providers": bson.M{
			"$elemMatch": bson.M{
				"code":   providerCode,
				"status": true,
			},
		},
	}

	result := a.mongodb.Collection(applicationCollection).FindOne(ctx, filter)
	err := result.Decode(&application)
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return false, errtax.New(errtax.NOT_FOUND, err.Error())
	case err != nil:
		return false, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return true, nil
}

func (a *applicationRepository) GetAllApplications(ctx context.Context, filters map[string]interface{}) ([]*domain.Application, error) {
	collections, err := a.mongodb.Collection(applicationCollection).Find(ctx, filters)
	if err != nil {
		return nil, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	var applications []*domain.Application
	if err := collections.All(ctx, &applications); err != nil {
		return nil, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return applications, nil
}

func (a *applicationRepository) GetAllApplicationsPaginated(ctx context.Context, filters map[string]interface{}, params pagination.PaginationParams) ([]*domain.Application, int64, error) {
	opts := options.Find()

	opts.SetSkip(int64(pagination.GetOffset(params.Page, params.Limit)))
	opts.SetLimit(int64(params.Limit))

	sortOption := pagination.GetMongoDBSortOptions(params.Sort, params.Order)
	if sortOption != nil {
		opts.SetSort(sortOption)
	}

	cursor, err := a.mongodb.Collection(applicationCollection).Find(ctx, filters, opts)
	if err != nil {
		return nil, 0, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	var applications []*domain.Application
	if err := cursor.All(ctx, &applications); err != nil {
		return nil, 0, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	total, err := a.mongodb.Collection(applicationCollection).CountDocuments(ctx, filters)
	if err != nil {
		return nil, 0, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return applications, total, nil
}

func (a *applicationRepository) GetApplicationByID(ctx context.Context, id string) (*domain.Application, error) {
	var application domain.Application
	result := a.mongodb.Collection(applicationCollection).FindOne(ctx, bson.M{"_id": uuid.MustParse(id)})
	err := result.Decode(&application)

	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, errtax.New(errtax.NOT_FOUND, "provider not found")
	case err != nil:
		return nil, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return &application, nil
}

func (a *applicationRepository) UpdateApplicationByID(ctx context.Context, app map[string]interface{}, id string) error {
	filter := bson.M{"_id": uuid.MustParse(id)}
	updated := bson.M{
		"$set": app,
	}
	_, err := a.mongodb.Collection(applicationCollection).UpdateOne(ctx, filter, updated)
	return errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
}

func (a *applicationRepository) CreateApplication(ctx context.Context, app *domain.Application) error {
	_, err := a.mongodb.Collection(applicationCollection).InsertOne(ctx, app)
	return errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
}

func (a *applicationRepository) GetApplicationByClientID(ctx context.Context, clientID string) (*domain.Application, error) {
	var application domain.Application
	result := a.mongodb.Collection(applicationCollection).FindOne(ctx, map[string]interface{}{"client_id": clientID})
	err := result.Decode(&application)

	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, errtax.New(errtax.NOT_FOUND, "provider not found")
	case err != nil:
		return nil, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return &application, nil
}

func NewApplicationRepository(mongodb mongodb.Database) domain.ApplicationRepository {
	return &applicationRepository{
		mongodb: mongodb,
	}
}
