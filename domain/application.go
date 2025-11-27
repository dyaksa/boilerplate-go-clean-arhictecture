package domain

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/null"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/pagination"
	"github.com/google/uuid"
)

type ApplicationStatus string

const (
	ApplicationStatusActive   ApplicationStatus = "active"
	ApplicationStatusInactive ApplicationStatus = "inactive"
	ApplicationStatusRevoked  ApplicationStatus = "revoked"
)

type Application struct {
	ID               uuid.UUID                `bson:"_id"`
	TenantID         uuid.UUID                `bson:"tenant_id"`
	Name             string                   `bson:"name"`
	ClientID         string                   `bson:"client_id"`
	ClientSecretHash string                   `bson:"client_secret_hash"`
	RedirectURI      string                   `bson:"redirect_uri"`
	Status           ApplicationStatus        `bson:"status"`
	RevokedAt        null.NullTime            `bson:"revoked_at"`
	CreatedAt        null.NullTime            `bson:"created_at"`
	UpdatedAt        null.NullTime            `bson:"updated_at"`
	DeletedAt        null.NullTime            `bson:"deleted_at"`
	Providers        []map[string]interface{} `bson:"providers"`
}

type ApplicationRepository interface {
	CreateApplication(ctx context.Context, app *Application) error
	GetAllApplications(ctx context.Context, filter map[string]interface{}) ([]*Application, error)
	GetAllApplicationsPaginated(ctx context.Context, filter map[string]interface{}, params pagination.PaginationParams) ([]*Application, int64, error)
	GetApplicationByClientID(ctx context.Context, clientID string) (*Application, error)
	GetApplicationByID(ctx context.Context, id string) (*Application, error)
	UpdateApplicationByID(ctx context.Context, app map[string]interface{}, id string) error
	FindOneProviderActiveInApplication(ctx context.Context, appID string, providerCode string) (bool, error)
}

type ApplicationUsecase interface {
	CreateApplication(ctx context.Context, body *presenter.CreateApplicationRequest) error
	GetAllApplications(ctx context.Context, query presenter.QueryGetAllApplication) ([]*presenter.GetAllApplicationResponseFormatter, error)
	GetAllApplicationsPaginated(ctx context.Context, query presenter.QueryGetAllApplication) ([]*presenter.GetAllApplicationResponseFormatter, pagination.PaginationMetadata, error)
	GetApplicationByClientID(ctx context.Context, clientID string) (*Application, error)
	RegenerateClientSecret(ctx context.Context, appID string) (string, error)
	AssignProviderToApplication(ctx context.Context, body *presenter.AssignProviderToApplicationRequest) error
}
