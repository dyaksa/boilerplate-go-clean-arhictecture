package domain

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
)

type IdpUsecase interface {
	GooglePreLogin(ctx context.Context, tenantApplication presenter.TenantApplication) (*presenter.GooglePreLoginResponse, error)
	GoogleLogin(ctx context.Context, queryParams presenter.GoogleLoginQueryParams) (string, error)
	GoogleCallback(ctx context.Context, queryParams presenter.GoogleCallbackResponse) (string, error)
}
