package repository

import (
	"context"
	"encoding/json"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/redis"
)

type ssoStateRepository struct {
	rdb redis.Client
}

func getKey(state string) string {
	return "sso_state:" + state
}

func (s *ssoStateRepository) DeleteState(ctx context.Context, state string) error {
	key := getKey(state)
	return s.rdb.Database().Delete(ctx, key)
}

func (s *ssoStateRepository) GetState(ctx context.Context, state string) (*domain.SSOState, error) {
	key := getKey(state)
	result, err := s.rdb.Database().Get(ctx, key)
	if err != nil {
		return nil, err
	}

	var ssoState domain.SSOState
	if err := json.Unmarshal([]byte(result), &ssoState); err != nil {
		return nil, err
	}

	return &ssoState, nil
}

func (s *ssoStateRepository) SaveState(ctx context.Context, state string, data *domain.SSOState) error {
	key := getKey(state)
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}

	_, err = s.rdb.Database().SetNX(ctx, key, bytes, data.ExpiresAt)
	if err != nil {
		return err
	}
	return nil
}

func NewSsoStateRepository(rdb redis.Client) domain.SSOStateRepository {
	return &ssoStateRepository{
		rdb: rdb,
	}
}
