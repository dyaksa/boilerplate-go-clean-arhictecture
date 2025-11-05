package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/infrastructure/pqsql"
)

type userRepository struct {
	database pqsql.Client
}

func (ur *userRepository) Create(ctx context.Context, user *domain.User) error {
	panic("unimplemented")
}

func (ur *userRepository) GetUserByEmail(ctx context.Context, email_bidx string) (*domain.User, error) {
	builder := sq.Select("id", "name", "email").From("users").Where(sq.Eq{"email_bidx": email_bidx})
	query, args, err := builder.ToSql()
	if err != nil {
		return nil, err
	}

	res := ur.database.Database().QueryRowContext(ctx, query, args...)

	user := &domain.User{}
	err = res.Scan(user.ScanDestinations()...)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("user not found")
	case err != nil:
		return nil, err
	}

	return user, nil
}

func NewUserRepository(db pqsql.Client) domain.UserRepository {
	return &userRepository{
		database: db,
	}
}
