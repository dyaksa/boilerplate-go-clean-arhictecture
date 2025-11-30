package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
)

type ssoAuthRepository struct {
	rdb redis.Database
}

func getKeyCode(code string) string {
	return "sso_auth:" + code
}

// DeleteAuthCode implements domain.SSOAuthRepository.
func (s *ssoAuthRepository) DeleteAuthCode(ctx context.Context, code string) error {
	key := getKeyCode(code)
	return s.rdb.Delete(ctx, key)
}

// GetAuthCode implements domain.SSOAuthRepository.
func (s *ssoAuthRepository) GetAuthCode(ctx context.Context, code string) (*domain.SSOAuth, error) {
	var ssOAuth domain.SSOAuth
	result, err := s.rdb.Get(ctx, getKeyCode(code))
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal([]byte(result), &ssOAuth); err != nil {
		return nil, err
	}

	return &ssOAuth, nil
}

// SaveAuthCode implements domain.SSOAuthRepository.
func (s *ssoAuthRepository) SaveAuthCode(ctx context.Context, code string, value interface{}, expiration time.Duration) error {
	bytes, err := json.Marshal(value)
	if err != nil {
		return err
	}

	_, err = s.rdb.SetNX(ctx, getKeyCode(code), string(bytes), expiration)
	if err != nil {
		return err
	}

	return nil
}

func NewSsoAuthRepository(rdb redis.Database) domain.SSOAuthRepository {
	return &ssoAuthRepository{
		rdb: rdb,
	}
}
