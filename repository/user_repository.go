package repository

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/mongodb"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/aesx"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/hmacx"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var userCollection = "users"

type useRepository struct {
	mongodb mongodb.Database
	aesx    aesx.Aesx
	hmacx   hmacx.Hmacx
}

func (ur *useRepository) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	result := ur.mongodb.Collection(userCollection).FindOne(ctx, bson.M{"_id": uuid.MustParse(id)})
	if err := result.Decode(&user); err != nil {
		return nil, err
	}

	if err := user.BuildDecryptData(ur.aesx); err != nil {
		return nil, err
	}

	return &user, nil
}

func NewUserRepository(db mongodb.Database, aesx aesx.Aesx, hmacx hmacx.Hmacx) domain.UserRepository {
	return &useRepository{
		mongodb: db,
		aesx:    aesx,
		hmacx:   hmacx,
	}
}

func (ur *useRepository) CreateUser(ctx context.Context, user *domain.User) error {
	if err := user.BuildEncryptData(ur.aesx, ur.hmacx); err != nil {
		return err
	}

	_, err := ur.mongodb.Collection(userCollection).InsertOne(ctx, &user)
	if err != nil {
		return err
	}
	return nil
}

func (ur *useRepository) GetUserByEmailHash(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User

	emailHash, err := ur.hmacx.Sign([]byte(email))
	if err != nil {
		return nil, err
	}

	result := ur.mongodb.Collection(userCollection).FindOne(ctx, bson.M{"email_bidx": emailHash})
	if err := result.Decode(&user); err != nil {
		return nil, err
	}

	if err := user.BuildDecryptData(ur.aesx); err != nil {
		return nil, err
	}

	return &user, nil
}
