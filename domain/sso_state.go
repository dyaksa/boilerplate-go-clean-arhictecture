package domain

import (
	"context"
	"time"
)

type SSOState struct {
	ApplicationID string        `json:"application_id"`
	TenantID      string        `json:"tenant_id"`
	ExpiresAt     time.Duration `json:"expires_at"`
	RedirectURI   string        `json:"redirect_uri"`
}

type SSOStateRepository interface {
	SaveState(ctx context.Context, state string, data *SSOState) error
	GetState(ctx context.Context, state string) (*SSOState, error)
	DeleteState(ctx context.Context, state string) error
}
