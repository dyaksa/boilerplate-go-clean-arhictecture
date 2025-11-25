package domain

import (
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/null"
	"github.com/google/uuid"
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

type Providers struct {
	ID             uuid.UUID              `bson:"_id"`
	Code           string                 `bson:"code"`
	Name           string                 `bson:"name"`
	Category       ProviderCategory       `bson:"category"`
	CredentialType ProviderCredentialType `bson:"credential_type"`
	CreatedAt      null.NullTime          `bson:"created_at"`
	UpdatedAt      null.NullTime          `bson:"updated_at"`
	DeletedAt      null.NullTime          `bson:"deleted_at"`
}
