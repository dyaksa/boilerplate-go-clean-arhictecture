package usecase

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-architecture/domain"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// stubUserRepository stands in for Postgres. The point of the layering is that
// this test needs no database at all.
type stubUserRepository struct {
	user *domain.User
	err  error

	gotEmailBidx string
}

func (s *stubUserRepository) GetUserByEmail(_ context.Context, emailBidx string) (*domain.User, error) {
	s.gotEmailBidx = emailBidx
	return s.user, s.err
}

// stubHasher records what it was asked to hash and returns a predictable
// blind index.
type stubHasher struct{}

func (stubHasher) HashString(s string) string { return "bidx:" + s }

func newTestUsecase(repo domain.UserRepository) domain.LoginUsecase {
	return NewLoginUsecase(repo, stubHasher{}, domain.TokenConfig{
		AccessSecret:      "access-secret",
		RefreshSecret:     "refresh-secret",
		AccessExpiryHour:  2,
		RefreshExpiryHour: 168,
	}, time.Second)
}

func mustHash(t *testing.T, password string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hashing fixture password: %v", err)
	}
	return string(h)
}

func TestLoginSuccess(t *testing.T) {
	repo := &stubUserRepository{user: &domain.User{
		ID:       uuid.New(),
		Name:     "Dyaksa",
		Password: mustHash(t, "password123"),
	}}

	res, err := newTestUsecase(repo).Login(context.Background(), domain.LoginRequest{
		Email:    "dyaksa@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if res.AccessToken == "" || res.RefreshToken == "" {
		t.Fatal("expected both tokens to be issued")
	}
	if res.AccessToken == res.RefreshToken {
		t.Fatal("access and refresh tokens must not be identical")
	}
	// The repository must be queried by blind index, never by plaintext email.
	if repo.gotEmailBidx != "bidx:dyaksa@example.com" {
		t.Fatalf("repository queried with %q, want the hashed blind index", repo.gotEmailBidx)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	repo := &stubUserRepository{user: &domain.User{
		ID:       uuid.New(),
		Password: mustHash(t, "password123"),
	}}

	_, err := newTestUsecase(repo).Login(context.Background(), domain.LoginRequest{
		Email:    "dyaksa@example.com",
		Password: "wrong-password",
	})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("got %v, want ErrInvalidCredentials", err)
	}
}

// An unknown email must fail exactly like a wrong password, otherwise the
// endpoint leaks which accounts exist.
func TestLoginUnknownEmailIsIndistinguishable(t *testing.T) {
	repo := &stubUserRepository{err: sql.ErrNoRows}

	_, err := newTestUsecase(repo).Login(context.Background(), domain.LoginRequest{
		Email:    "nobody@example.com",
		Password: "password123",
	})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("got %v, want ErrInvalidCredentials", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		t.Fatal("sql.ErrNoRows must not leak past the use case")
	}
}

// A genuine infrastructure failure must NOT be flattened into a credential
// error, or real outages get reported to users as bad passwords.
func TestLoginRepositoryErrorPropagates(t *testing.T) {
	wantErr := errors.New("connection refused")
	repo := &stubUserRepository{err: wantErr}

	_, err := newTestUsecase(repo).Login(context.Background(), domain.LoginRequest{
		Email:    "dyaksa@example.com",
		Password: "password123",
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got %v, want the repository error to propagate", err)
	}
	if errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatal("infrastructure failure must not masquerade as invalid credentials")
	}
}
