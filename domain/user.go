package domain

import (
	"context"

	"github.com/dyaksa/encryption-pii/crypto/types"
	"github.com/google/uuid"
)

type User struct {
	ID    uuid.UUID       `json:"id"`
	Name  string          `json:"name"`
	Email types.AESCipher `json:"email"`
	// The tag belongs on the *Bidx field, not on the plaintext field:
	// encryption-pii derives the source field name by stripping the trailing
	// "Bidx" (crypto/utils.go: field.Name[:len(field.Name)-4]). With the tag on
	// Email it would look up a field named "E" and panic on a zero Value.
	EmailBidx string `json:"email_bidx" full_text_search:"true"`
	Password  string `json:"password"`
}

// ScanDestinations must use a pointer receiver: with a value receiver the
// returned addresses point at fields of a copy, so sql.Scan writes into the
// copy and every scanned value is silently discarded.
func (u *User) ScanDestinations() []interface{} {
	return []interface{}{
		&u.ID,
		&u.Name,
		&u.Email,
	}
}

func (u *User) To() any {
	return u
}

type UserRepository interface {
	GetUserByEmail(ctx context.Context, email_bidx string) (*User, error)
}
