package domain

import (
	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
)

type JwtCustomClaims struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	TenantID      string    `json:"tenant_id,omitempty"`
	ApplicationID string    `json:"application_id,omitempty"`
	jwt.StandardClaims
}
