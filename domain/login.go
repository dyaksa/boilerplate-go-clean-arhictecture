package domain

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

// LoginRequest is the use case boundary input. Kept separate from User so a
// transport payload never binds straight onto the entity.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// UnmarshalJSON normalises the email before the binding validators run.
// Trimming in the use case is too late: `email` validation happens during
// binding, so a pasted "  User@Example.com  " is rejected as malformed before
// any use case code executes. Password is left byte-for-byte intact.
func (r *LoginRequest) UnmarshalJSON(data []byte) error {
	type alias LoginRequest // sheds the method set, so this does not recurse

	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	decoded.Email = strings.ToLower(strings.TrimSpace(decoded.Email))
	*r = LoginRequest(decoded)
	return nil
}

// LoginResponse carries only what a client may see. There is no password field
// here, so it cannot leak by accident.
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// TokenConfig holds the signing material the use case needs, so the use case
// never imports the bootstrap/config package.
type TokenConfig struct {
	AccessSecret      string
	RefreshSecret     string
	AccessExpiryHour  int
	RefreshExpiryHour int
}

type LoginUsecase interface {
	Login(ctx context.Context, req LoginRequest) (*LoginResponse, error)
}
