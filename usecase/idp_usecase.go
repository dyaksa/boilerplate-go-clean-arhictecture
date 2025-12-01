package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/errtax"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/tokenutils"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/helpers"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/oidc/googleid"
	"github.com/redis/go-redis/v9"
)

type idpUsecase struct {
	ssoStateRepository    domain.SSOStateRepository
	applicationRepository domain.ApplicationRepository
	userRepository        domain.UserRepository
	ssoAuthRepository     domain.SSOAuthRepository
	env                   *bootstrap.Env
}

func (i *idpUsecase) GetUserProfile(ctx context.Context, userID string) (*presenter.GetUserProfileResponse, error) {
	var (
		response presenter.GetUserProfileResponse
		user     *domain.User
		err      error
	)
	user, err = i.userRepository.GetUserByID(ctx, userID)
	if err != nil {
		return nil, errtax.New(errtax.NOT_FOUND, "user can not exists")
	}

	response.ID = user.ID.String()
	response.Name = user.Name
	response.Email = user.Email

	return &response, nil
}

func (i *idpUsecase) GetToken(ctx context.Context, queryParams presenter.GetTokenRequest) (*presenter.GetTokenResponse, error) {
	var (
		response presenter.GetTokenResponse
		token    string
		err      error
		authData *domain.SSOAuth
		authUser *domain.User
	)

	authData, err = i.ssoAuthRepository.GetAuthCode(ctx, queryParams.Code)
	if err != nil {
		return nil, errtax.New(errtax.FORBIDDEN, "invalid or expired code")
	}

	if authData.ApplicationID != queryParams.ApplicationID || authData.TenantID != queryParams.TenantID {
		return nil, errtax.New(errtax.FORBIDDEN, "invalid code for this application or tenant")
	}

	authUser, err = i.userRepository.GetUserByID(ctx, authData.UserID)
	if err != nil {
		return nil, errtax.New(errtax.NOT_FOUND, "user can not exists")
	}

	token, err = tokenutils.CreateAccessTokenWithTenantApp(authUser, authData.TenantID, authData.ApplicationID, i.env.JWTAccessTokenSecret, 1)
	if err != nil {
		return nil, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	if err = i.ssoAuthRepository.DeleteAuthCode(ctx, queryParams.Code); err != nil {
		return nil, errtax.New(errtax.INTERNAL_SERVER_ERROR, err.Error())
	}

	response.Token = token
	return &response, nil
}

func (i *idpUsecase) GoogleCallback(ctx context.Context, queryParams presenter.GoogleCallbackResponse) (string, error) {
	orchestrator := NewCommandBuildRedirectURI()

	commandInput := CommandInput{
		SSOStateRepository: i.ssoStateRepository,
		UserRepository:     i.userRepository,
		SSOAuthRepository:  i.ssoAuthRepository,
		Code:               queryParams.Code,
		State:              queryParams.State,
		Env:                i.env,
	}

	result, err := orchestrator.Execute(ctx, commandInput)
	if err != nil {
		return "", err
	}

	return result.redirectURI, nil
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
		return nil, errtax.New(errtax.NOT_FOUND, err.Error())
	}

	application, err := i.applicationRepository.GetApplicationByID(ctx, tenantApplication.ApplicationID)
	if err != nil {
		return nil, errtax.New(errtax.NOT_FOUND, err.Error())
	}

	state := helpers.GenerateSSOState(i.env.SSOStateHMACKey, tenantApplication.ApplicationID)
	ssoStateData := domain.SSOState{
		ApplicationID: tenantApplication.ApplicationID,
		TenantID:      tenantApplication.TenantID,
		ExpiresAt:     60 * time.Minute, // 1 hour
		RedirectURI:   application.RedirectURI,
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
	userRepository domain.UserRepository,
	ssoAuthRepository domain.SSOAuthRepository,
	env *bootstrap.Env,
) domain.IdpUsecase {
	return &idpUsecase{
		ssoStateRepository:    ssoStateRepository,
		applicationRepository: applicationRepository,
		userRepository:        userRepository,
		ssoAuthRepository:     ssoAuthRepository,
		env:                   env,
	}
}
