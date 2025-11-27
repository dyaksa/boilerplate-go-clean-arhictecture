package domain

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/null"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ProviderCategory string

type ProviderCredentialType string

const (
	ProviderCategoryPassword  ProviderCategory = "password"
	ProviderCategoryOAuth2    ProviderCategory = "oauth2"
	ProviderCategoryOTP       ProviderCategory = "otp"
	ProviderCategoryMagicLink ProviderCategory = "magic_link"
	ProviderCategoryBiometric ProviderCategory = "biometric"
)

const (
	ProviderCredentialEmail    ProviderCredentialType = "email"
	ProviderCredentialUsername ProviderCredentialType = "username"
	ProviderCredentialPhone    ProviderCredentialType = "phone"
)

type Provider struct {
	ID             uuid.UUID              `bson:"_id"`
	Code           string                 `bson:"code"`
	Name           string                 `bson:"name"`
	Category       ProviderCategory       `bson:"category"`
	CredentialType ProviderCredentialType `bson:"credential_type"`
	Status         bool                   `bson:"status"`
	CreatedAt      null.NullTime          `bson:"created_at"`
	UpdatedAt      null.NullTime          `bson:"updated_at"`
	DeletedAt      null.NullTime          `bson:"deleted_at"`
}

type ProviderRepository interface {
	CreateProvider(ctx context.Context, provider *Provider) error
	GetAllProviders(ctx context.Context, filter bson.M) ([]*Provider, error)
	GetProviderByCode(ctx context.Context, code string) (*Provider, error)
	GetProviderByID(ctx context.Context, id string) (*Provider, error)
	ProviderIsActive(ctx context.Context, code string) (bool, error)
}

type ProviderUsecase interface {
	CreateProvider(ctx context.Context, body *presenter.CreateProviderRequest) error
	GetAllProviders(ctx context.Context, queryParams presenter.QueryGetAllProvider) ([]*presenter.ProviderFormatter, error)
}
