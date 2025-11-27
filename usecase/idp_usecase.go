package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/helpers"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/oidc/googleid"
	"github.com/redis/go-redis/v9"
)

type idpUsecase struct {
	ssoStateRepository    domain.SSOStateRepository
	applicationRepository domain.ApplicationRepository
}

func (i *idpUsecase) GoogleCallback(ctx context.Context, queryParams presenter.GoogleCallbackResponse) (string, error) {
	_, err := i.ssoStateRepository.GetState(ctx, queryParams.State)

	switch {
	case errors.Is(err, redis.Nil):
		return "", errors.New("invalid or expired state")
	case err != nil:
		return "", err
	}

	token, err := googleid.ExchangeCodeForToken(queryParams.Code)
	if err != nil {
		return "", err
	}

	claims, err := googleid.ParseGoogleIDToken(token)
	if err != nil {
		return "", err
	}

	if err := i.ssoStateRepository.DeleteState(ctx, queryParams.State); err != nil {
		return "", err
	}

	return claims.Email, nil
}

func (i *idpUsecase) GoogleLogin(ctx context.Context, queryParams presenter.GoogleLoginQueryParams) (string, error) {
	_, err := i.ssoStateRepository.GetState(ctx, queryParams.State)
	switch {
	case errors.Is(err, redis.Nil):
		return "", errors.New("invalid or expired state")
	case err != nil:
		return "", err
	}

	responseUrl := googleid.BuildGoogleOAuthURL(queryParams.State)
	return responseUrl, nil
}

func (i *idpUsecase) GooglePreLogin(ctx context.Context, tenantApplication presenter.TenantApplication) (*presenter.GooglePreLoginResponse, error) {
	var response = new(presenter.GooglePreLoginResponse)

	ok, err := i.applicationRepository.FindOneProviderActiveInApplication(ctx, tenantApplication.ApplicationID, "google")
	if err != nil && !ok {
		return nil, err
	}

	state := helpers.GenerateSSOState("CrhtSokxEqWzv8TVxT40iRfySdUAMaz3", "app_hvmfan_1757920716")
	ssoStateData := domain.SSOState{
		ApplicationID: tenantApplication.ApplicationID,
		TenantID:      tenantApplication.TenantID,
		ExpiresAt:     60 * time.Minute, // 5 minutes
		RedirectURI:   "http://localhost:8080/api/v1/idp/google/callback",
	}

	if err := i.ssoStateRepository.SaveState(ctx, state, &ssoStateData); err != nil {
		return nil, err
	}

	response.RedirectURL = googleid.BuildGooglePreLoginURL(state)
	return response, nil
}

func NewIdpUsecase(
	ssoStateRepository domain.SSOStateRepository,
	applicationRepository domain.ApplicationRepository,
) domain.IdpUsecase {
	return &idpUsecase{
		ssoStateRepository:    ssoStateRepository,
		applicationRepository: applicationRepository,
	}
}
