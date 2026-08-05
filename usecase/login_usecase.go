package usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-architecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-architecture/pkg/tokenutils"
	"golang.org/x/crypto/bcrypt"
)

type loginUsecase struct {
	userRepository domain.UserRepository
	hasher         domain.Hasher
	tokenConfig    domain.TokenConfig
	contextTimeout time.Duration
}

func NewLoginUsecase(
	ur domain.UserRepository,
	hasher domain.Hasher,
	tokenConfig domain.TokenConfig,
	timeout time.Duration,
) domain.LoginUsecase {
	return &loginUsecase{
		userRepository: ur,
		hasher:         hasher,
		tokenConfig:    tokenConfig,
		contextTimeout: timeout,
	}
}

func (lu *loginUsecase) Login(ctx context.Context, req domain.LoginRequest) (*domain.LoginResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, lu.contextTimeout)
	defer cancel()

	// The blind index is written over the lowercased email (encryption-pii
	// hashes strings.ToLower(value) on the way in), but HashString does not
	// lowercase for us. Normalising here is what makes a mixed-case login
	// find its row at all.
	emailBidx := lu.hasher.HashString(strings.ToLower(strings.TrimSpace(req.Email)))

	user, err := lu.userRepository.GetUserByEmail(ctx, emailBidx)
	if err != nil {
		// An unknown email and a wrong password must be indistinguishable to
		// the caller, otherwise this endpoint becomes an account enumerator.
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	accessToken, err := tokenutils.CreateAccessToken(user, lu.tokenConfig.AccessSecret, lu.tokenConfig.AccessExpiryHour)
	if err != nil {
		return nil, err
	}

	refreshToken, err := tokenutils.CreateRefreshAccessToken(user, lu.tokenConfig.RefreshSecret, lu.tokenConfig.RefreshExpiryHour)
	if err != nil {
		return nil, err
	}

	return &domain.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
