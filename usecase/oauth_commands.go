package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/bootstrap"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/null"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/helpers"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/oidc/googleid"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Command interface {
	Execute(ctx context.Context, input CommandInput) (CommandResult, error)
}

type CommandInput struct {
	Token              string
	State              string
	Code               string
	SSOStateRepository domain.SSOStateRepository
	UserRepository     domain.UserRepository
	SSOAuthRepository  domain.SSOAuthRepository
	Env                *bootstrap.Env
	Claims             *presenter.Claims
	SSOState           *domain.SSOState
	User               *domain.User
}

type CommandResult struct {
	token       string
	authCode    string
	redirectURI string
	state       *domain.SSOState
	claims      *presenter.Claims
	user        *domain.User
}

type ValidationState struct{}

func (v *ValidationState) Execute(ctx context.Context, input CommandInput) (CommandResult, error) {
	state, err := input.SSOStateRepository.GetState(ctx, input.State)
	switch {
	case errors.Is(err, redis.Nil):
		return CommandResult{}, errors.New("invalid or expired state")
	case err != nil:
		return CommandResult{}, err
	}

	return CommandResult{state: state}, nil
}

type ExchangeCodeForToken struct{}

func (e *ExchangeCodeForToken) Execute(ctx context.Context, input CommandInput) (CommandResult, error) {
	token, err := googleid.ExchangeCodeForToken(input.Code)
	if err != nil {
		return CommandResult{}, err
	}

	return CommandResult{token: token}, nil
}

type ParseGoogleIDToken struct{}

func (p *ParseGoogleIDToken) Execute(ctx context.Context, input CommandInput) (CommandResult, error) {
	googleIDInfo, err := googleid.ParseGoogleIDToken(input.Token)
	if err != nil {
		return CommandResult{}, err
	}

	return CommandResult{claims: googleIDInfo}, nil
}

type GetUserEmailHash struct{}

func (g *GetUserEmailHash) Execute(ctx context.Context, input CommandInput) (CommandResult, error) {
	user, err := input.UserRepository.GetUserByEmailHash(ctx, input.Claims.Email)
	if err != nil && err.Error() != mongo.ErrNoDocuments.Error() {
		return CommandResult{}, err
	}

	if user == nil {
		user = &domain.User{
			ID:    uuid.New(),
			Email: input.Claims.Email,
			Name:  input.Claims.Name,
			CreatedAt: null.NullTime{
				Valid: true,
				Time:  time.Now(),
			},
			UpdatedAt: null.NullTime{
				Valid: false,
				Time:  time.Time{},
			},
		}
		if err := input.UserRepository.CreateUser(ctx, user); err != nil {
			return CommandResult{}, err
		}
	}

	return CommandResult{
		user: user,
	}, nil
}

type GenerateSSOAuthToken struct{}

func (g *GenerateSSOAuthToken) Execute(ctx context.Context, input CommandInput) (CommandResult, error) {
	authCode := helpers.GenerateAuthCode(input.Env.SSOAuthCodeHMACKey, input.SSOState.ApplicationID)

	ssoAuthData := &domain.SSOAuth{
		UserID:        input.User.ID.String(),
		TenantID:      input.SSOState.TenantID,
		ApplicationID: input.SSOState.ApplicationID,
		ExpiresAt:     10 * time.Minute,
	}

	if err := input.SSOAuthRepository.SaveAuthCode(ctx, authCode, ssoAuthData, ssoAuthData.ExpiresAt); err != nil {
		return CommandResult{}, err
	}

	if err := input.SSOStateRepository.DeleteState(ctx, input.State); err != nil {
		return CommandResult{}, err
	}

	return CommandResult{
		authCode: authCode,
	}, nil
}

type BuildCallbackRedirectURI struct {
	ValidationState      Command
	ExchangeCodeForToken Command
	ParseGoogleIDToken   Command
	GetUserEmailHash     Command
	GenerateSSOAuthToken Command
}

func (b *BuildCallbackRedirectURI) Execute(ctx context.Context, input CommandInput) (result CommandResult, err error) {
	result, err = b.ValidationState.Execute(ctx, input)
	if err != nil {
		return CommandResult{}, err
	}
	input.SSOState = result.state

	result, err = b.ExchangeCodeForToken.Execute(ctx, input)
	if err != nil {
		return CommandResult{}, err
	}
	input.Token = result.token

	result, err = b.ParseGoogleIDToken.Execute(ctx, input)
	if err != nil {
		return CommandResult{}, err
	}
	input.Claims = result.claims

	result, err = b.GetUserEmailHash.Execute(ctx, input)
	if err != nil {
		return CommandResult{}, err
	}
	input.User = result.user

	result, err = b.GenerateSSOAuthToken.Execute(ctx, input)
	if err != nil {
		return CommandResult{}, err
	}

	redirectURI := helpers.BuildCallbackRedirectURI(input.SSOState.RedirectURI, result.authCode)
	return CommandResult{
		redirectURI: redirectURI,
	}, nil
}

func NewCommandBuildRedirectURI() Command {
	return &BuildCallbackRedirectURI{
		ValidationState:      &ValidationState{},
		ExchangeCodeForToken: &ExchangeCodeForToken{},
		ParseGoogleIDToken:   &ParseGoogleIDToken{},
		GetUserEmailHash:     &GetUserEmailHash{},
		GenerateSSOAuthToken: &GenerateSSOAuthToken{},
	}
}
