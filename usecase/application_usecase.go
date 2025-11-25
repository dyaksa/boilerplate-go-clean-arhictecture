package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/null"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/helpers"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/password"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type applicationUsecase struct {
	applicationRepository domain.ApplicationRepository
	tenantRepository      domain.TenantRepository
}

// GetAllApplications implements domain.ApplicationUsecase.
func (a *applicationUsecase) GetAllApplications(ctx context.Context) ([]*presenter.GetAllApplicationResponseFormatter, error) {
	panic("unimplemented")
}

func (a *applicationUsecase) RegenerateClientSecret(ctx context.Context, appID string) (string, error) {
	_, err := a.applicationRepository.GetApplicationByID(ctx, appID)
	if err != nil {
		return "", err
	}

	newClientSecret := helpers.GenerateClientSecret()
	newClientSecretHash, err := password.HashPassword(newClientSecret, 10)
	if err != nil {
		return "", err
	}

	updateData := map[string]interface{}{
		"client_secret_hash": newClientSecretHash,
		"updated_at": null.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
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

	clientSecret := helpers.GenerateClientSecret()
	clientSecretHashed, err := password.HashPassword(clientSecret, 10)
	if err != nil {
		return err
	}

	newApplication := &domain.Application{
		ID:               uuid.New(),
		TenantID:         uuid.MustParse(existTenant.ID.String()),
		Name:             body.Name,
		RedirectURI:      body.RedirectURI,
		ClientID:         helpers.GenerateCliendID(),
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
) domain.ApplicationUsecase {
	return &applicationUsecase{
		applicationRepository: applicationRepository,
		tenantRepository:      tenantRepository,
	}
}
