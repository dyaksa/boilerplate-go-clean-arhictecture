package usecase

import (
	"context"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/errtax"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/null"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type providerUsecase struct {
	providerRepository domain.ProviderRepository
}

func (p *providerUsecase) CreateProvider(ctx context.Context, body *presenter.CreateProviderRequest) error {
	existProvider, err := p.providerRepository.GetProviderByCode(ctx, body.Code)
	if err != nil && err.Error() != mongo.ErrNoDocuments.Error() {
		return err
	}

	if existProvider != nil {
		return errtax.New(errtax.CONFLICT, "provider has been exists")
	}

	newProvider := &domain.Providers{
		ID:             uuid.New(),
		Code:           body.Code,
		Name:           body.Name,
		Category:       domain.ProviderCategory(body.Category),
		CredentialType: domain.ProviderCredentialType(body.CredentialType),
		Status:         true,
		CreatedAt: null.NullTime{
			Valid: true,
			Time:  time.Now(),
		},
		UpdatedAt: null.NullTime{
			Valid: false,
			Time:  time.Time{},
		},
		DeletedAt: null.NullTime{
			Valid: false,
			Time:  time.Time{},
		},
	}

	if err := p.providerRepository.CreateProvider(ctx, newProvider); err != nil {
		return err
	}

	return nil
}

func (p *providerUsecase) GetAllProviders(ctx context.Context, queryParams presenter.QueryGetAllProvider) ([]*presenter.ProviderFormatter, error) {
	filters := queryParams.ToMap()

	providers, err := p.providerRepository.GetAllProviders(ctx, filters)
	if err != nil {
		return nil, err
	}

	var response []*presenter.ProviderFormatter
	for _, provider := range providers {
		response = append(response, &presenter.ProviderFormatter{
			ID:             provider.ID.String(),
			Code:           provider.Code,
			Name:           provider.Name,
			Category:       string(provider.Category),
			CredentialType: string(provider.CredentialType),
			Status:         provider.Status,
			CreatedAt:      provider.CreatedAt.Time.Format(time.RFC3339Nano),
			UpdatedAt:      provider.UpdatedAt.Time.Format(time.RFC3339Nano),
			DeletedAt:      provider.DeletedAt.Time.Format(time.RFC3339Nano),
		})
	}

	return response, nil
}

func NewProviderUsecase(providerRepo domain.ProviderRepository) domain.ProviderUsecase {
	return &providerUsecase{
		providerRepository: providerRepo,
	}
}
