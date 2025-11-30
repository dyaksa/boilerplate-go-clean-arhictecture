package domain

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/aesx"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/hmacx"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/null"
	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID     `bson:"_id"`
	Name      string        `bson:"name"`
	Email     string        `bson:"email"`
	EmailBidx string        `bson:"email_bidx"`
	Password  string        `bson:"password"`
	CreatedAt null.NullTime `bson:"created_at"`
	UpdatedAt null.NullTime `bson:"updated_at"`
}

func (u *User) BuildEncryptData(aesx aesx.Aesx, hmacx hmacx.Hmacx) error {
	emailBidx, err := hmacx.Sign([]byte(u.Email))
	if err != nil {
		return err
	}

	u.EmailBidx = string(emailBidx)

	encryptedEmail, err := aesx.Encrypt(u.Email)
	if err != nil {
		return err
	}
	u.Email = string(encryptedEmail)
	return nil
}

func (u *User) BuildDecryptData(aesx aesx.Aesx) error {
	decryptedEmail, err := aesx.Decrypt([]byte(u.Email))
	if err != nil {
		return err
	}
	u.Email = string(decryptedEmail)
	return nil
}

type UserRepository interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByEmailHash(ctx context.Context, email_bidx string) (*User, error)
	GetUserByID(ctx context.Context, id string) (*User, error)
}
