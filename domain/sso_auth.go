package domain

import (
	"context"
	"time"
)

type SSOAuth struct {
	ApplicationID string        `json:"application_id"`
	UserID        string        `json:"user_id"`
	TenantID      string        `json:"tenant_id"`
	ExpiresAt     time.Duration `json:"expires_at"`
}

type SSOAuthRepository interface {
	SaveAuthCode(ctx context.Context, code string, value interface{}, expiration time.Duration) error
	GetAuthCode(ctx context.Context, code string) (*SSOAuth, error)
	DeleteAuthCode(ctx context.Context, code string) error
}
