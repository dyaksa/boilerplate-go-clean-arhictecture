package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/errtax"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/null"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/pagination"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/helpers"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/password"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type applicationUsecase struct {
	applicationRepository domain.ApplicationRepository
	providerRepository    domain.ProviderRepository
	tenantRepository      domain.TenantRepository
}

func (a *applicationUsecase) AssignProviderToApplication(ctx context.Context, body *presenter.AssignProviderToApplicationRequest) error {
	existProvider, err := a.providerRepository.GetProviderByCode(ctx, body.ProviderCode)
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return errtax.New(errtax.NOT_FOUND, "provider not found")
	case err != nil:
		return errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	existApplication, err := a.applicationRepository.GetApplicationByID(ctx, body.ApplicationID)
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return errtax.New(errtax.NOT_FOUND, "application not found")
	case err != nil:
		return errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	providerData := bson.M{
		"code":           existProvider.Code,
		"name":           existProvider.Name,
		"category":       existProvider.Category,
		"credentialType": existProvider.CredentialType,
		"status":         true,
		"assigned_at":    time.Now(),
	}

	updatedData := bson.M{
		"providers": append(existApplication.Providers, providerData),
	}

	if err := a.applicationRepository.UpdateApplicationByID(ctx, updatedData, body.ApplicationID); err != nil {
		return errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	return nil
}

func (a *applicationUsecase) GetAllApplications(ctx context.Context, query presenter.QueryGetAllApplication) ([]*presenter.GetAllApplicationResponseFormatter, error) {
	filters := query.ApplyFilters()
	applications, err := a.applicationRepository.GetAllApplications(ctx, filters)
	if err != nil {
		return nil, err
	}

	var response []*presenter.GetAllApplicationResponseFormatter
	for _, app := range applications {
		response = append(response, &presenter.GetAllApplicationResponseFormatter{
			ID:        app.ID.String(),
			Name:      app.Name,
			Status:    string(app.Status),
			Providers: app.Providers,
			CreatedAt: app.CreatedAt.Time.Format(time.RFC3339Nano),
			UpdatedAt: app.UpdatedAt.Time.Format(time.RFC3339Nano),
		})
	}

	return response, nil
}

func (a *applicationUsecase) GetAllApplicationsPaginated(ctx context.Context, query presenter.QueryGetAllApplication) ([]*presenter.GetAllApplicationResponseFormatter, pagination.PaginationMetadata, error) {
	params := pagination.ParsePagination(query.PaginationParams)

	filters := query.ApplyFilters()
	applications, total, err := a.applicationRepository.GetAllApplicationsPaginated(ctx, filters, params)
	if err != nil {
		return nil, pagination.PaginationMetadata{}, err
	}

	var response []*presenter.GetAllApplicationResponseFormatter
	for _, app := range applications {
		response = append(response, &presenter.GetAllApplicationResponseFormatter{
			ID:        app.ID.String(),
			Name:      app.Name,
			Status:    string(app.Status),
			Providers: app.Providers,
			CreatedAt: app.CreatedAt.Time.Format(time.RFC3339Nano),
			UpdatedAt: app.UpdatedAt.Time.Format(time.RFC3339Nano),
		})
	}

	metadata := pagination.BuildPaginationMetadata(params.Page, params.Limit, total)
	return response, metadata, nil
}

func (a *applicationUsecase) RegenerateClientSecret(ctx context.Context, appID string) (string, error) {
	if err := uuid.Validate(appID); err != nil {
		return "", errors.New("invalid application ID format")
	}

	_, err := a.applicationRepository.GetApplicationByID(ctx, appID)
	if err != nil {
		return "", err
	}

	newClientSecret := helpers.GenerateClientSecret()
	newClientSecretHash, err := password.HashPassword(newClientSecret)
	if err != nil {
		return "", err
	}

	updateData := bson.M{
		"client_secret_hash": newClientSecretHash,
	}

	if err := a.applicationRepository.UpdateApplicationByID(ctx, updateData, appID); err != nil {
		return "", err
	}

	return newClientSecret, nil
}

func (a *applicationUsecase) CreateApplication(ctx context.Context, body *presenter.CreateApplicationRequest) error {
	existTenant, err := a.tenantRepository.GetTenantByID(ctx, body.TenantID)

	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return errors.New("tenant not found")
	case err != nil:
		return err
	}

	clientId := helpers.GenerateClientID()
	clientSecret := helpers.GenerateClientSecret()
	clientSecretHashed, err := password.HashPassword(clientSecret)
	if err != nil {
		return err
	}

	newApplication := &domain.Application{
		ID:               uuid.New(),
		TenantID:         uuid.MustParse(existTenant.ID.String()),
		Name:             body.Name,
		RedirectURI:      body.RedirectURI,
		ClientID:         clientId,
		ClientSecretHash: clientSecretHashed,
		Status:           domain.ApplicationStatusActive,
		CreatedAt: null.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		UpdatedAt: null.NullTime{
			Time:  time.Time{},
			Valid: false,
		},
		DeletedAt: null.NullTime{
			Time:  time.Time{},
			Valid: false,
		},
		Providers: make([]map[string]interface{}, 0, 10),
	}

	return a.applicationRepository.CreateApplication(ctx, newApplication)
}

func (a *applicationUsecase) GetApplicationByClientID(ctx context.Context, clientID string) (*domain.Application, error) {
	panic("unimplemented")
}

func NewApplicationUsecase(
	applicationRepository domain.ApplicationRepository,
	tenantRepository domain.TenantRepository,
	providerRepository domain.ProviderRepository,
) domain.ApplicationUsecase {
	return &applicationUsecase{
		applicationRepository: applicationRepository,
		tenantRepository:      tenantRepository,
		providerRepository:    providerRepository,
	}
}
