package repository

import (
	"context"

	"github.com/dyaksa/boilerplate-go-clean-architecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-architecture/infrastructure/pqsql"
)

type userRepository struct {
	database pqsql.Client
}

func NewUserRepository(db pqsql.Client) domain.UserRepository {
	return &userRepository{
		database: db,
	}
}

// GetUserByEmail looks a user up by the blind index of their email. The
// encrypted email column is deliberately not selected: login needs no
// plaintext email back, and skipping it keeps the AES cipher type out of this
// query path entirely.
func (ur *userRepository) GetUserByEmail(ctx context.Context, emailBidx string) (*domain.User, error) {
	const query = `SELECT id, name, email_bidx, password FROM users WHERE email_bidx = $1`

	row, err := ur.database.Database().QueryRowContext(ctx, query, emailBidx)
	if err != nil {
		return nil, err
	}

	var user domain.User
	if err := row.Scan(&user.ID, &user.Name, &user.EmailBidx, &user.Password); err != nil {
		// sql.ErrNoRows is returned as-is; the use case turns it into
		// ErrInvalidCredentials so callers cannot enumerate accounts.
		return nil, err
	}

	return &user, nil
}
