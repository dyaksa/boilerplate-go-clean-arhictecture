package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var applicationCollection = "applications"

type applicationRepository struct {
	mongodb mongodb.Database
}

func (a *applicationRepository) GetAllApplications(ctx context.Context, filters map[string]interface{}) ([]*domain.Application, error) {
	collections, err := a.mongodb.Collection(applicationCollection).Find(ctx, filters)
	if err != nil {
		return nil, err
	}

	var applications []*domain.Application
	if err := collections.All(ctx, &applications); err != nil {
		return nil, err
	}

	return applications, nil
}

func (a *applicationRepository) GetApplicationByID(ctx context.Context, id string) (*domain.Application, error) {
	var application domain.Application
	result := a.mongodb.Collection(applicationCollection).FindOne(ctx, bson.M{"_id": uuid.MustParse(id)})
	if err := result.Decode(&application); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("document not found")
		}
		return nil, err
	}

	return &application, nil
}

func (a *applicationRepository) UpdateApplicationByID(ctx context.Context, app map[string]interface{}, id string) error {
	filter := bson.M{"_id": uuid.MustParse(id)}
	update := bson.M{"$set": app}
	_, err := a.mongodb.Collection(applicationCollection).UpdateOne(ctx, filter, update)
	return err
}

func (a *applicationRepository) CreateApplication(ctx context.Context, app *domain.Application) error {
	_, err := a.mongodb.Collection(applicationCollection).InsertOne(ctx, app)
	return err
}

func (a *applicationRepository) GetApplicationByClientID(ctx context.Context, clientID string) (*domain.Application, error) {
	var application domain.Application
	result := a.mongodb.Collection(applicationCollection).FindOne(ctx, map[string]interface{}{"client_id": clientID})
	if err := result.Decode(&application); err != nil {
		return nil, err
	}

	return &application, nil
}

func NewApplicationRepository(mongodb mongodb.Database) domain.ApplicationRepository {
	return &applicationRepository{
		mongodb: mongodb,
	}
}
