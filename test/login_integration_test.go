//go:build integration

// Package test exercises the login slice end to end against a real
// PostgreSQL server: HTTP request -> gin route -> controller -> use case ->
// repository -> Postgres. Only the crypto hasher is stubbed, so the SQL, the
// column names, the scan targets and the wiring are all genuinely executed.
//
// Run with:
//
//	make test-integration
//
// PostgreSQL is started in an isolated Testcontainer for this test package.
package test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-architecture/api/controller"
	"github.com/dyaksa/boilerplate-go-clean-architecture/api/route"
	"github.com/dyaksa/boilerplate-go-clean-architecture/domain"
	"github.com/dyaksa/boilerplate-go-clean-architecture/infrastructure/pqsql"
	"github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log"
	"github.com/dyaksa/boilerplate-go-clean-architecture/pkg/log/logrus"
	"github.com/dyaksa/boilerplate-go-clean-architecture/repository"
	"github.com/dyaksa/boilerplate-go-clean-architecture/usecase"
	"github.com/gin-gonic/gin"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"golang.org/x/crypto/bcrypt"
)

var testDatabaseURL string

func TestMain(m *testing.M) {
	ctx := context.Background()
	container, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("sso_management_test"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		tcpostgres.WithInitScripts(filepath.Join("..", "migrations", "000001_create_users_table.up.sql")),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "starting postgres testcontainer: %v\n", err)
		os.Exit(1)
	}

	testDatabaseURL, err = container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = testcontainers.TerminateContainer(container)
		fmt.Fprintf(os.Stderr, "getting postgres testcontainer connection string: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	if err := testcontainers.TerminateContainer(container); err != nil {
		fmt.Fprintf(os.Stderr, "terminating postgres testcontainer: %v\n", err)
		code = 1
	}
	os.Exit(code)
}

// testHasher stands in for encryption-pii so the suite needs no AES key
// material. It mirrors the one property the use case relies on: the same input
// always yields the same blind index.
type testHasher struct{}

func (testHasher) HashString(s string) string { return "bidx-" + s }

func newTestLogger(t *testing.T) log.Logger {
	t.Helper()
	l, err := logrus.New(logrus.WithLevel("error"), logrus.WithJSONFormatter())
	if err != nil {
		t.Fatalf("building logger: %v", err)
	}
	return l
}

func newTestDB(t *testing.T) pqsql.Client {
	t.Helper()

	client, err := pqsql.NewClient(testDatabaseURL)
	if err != nil {
		t.Fatalf("opening postgres: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := client.Ping(ctx); err != nil {
		t.Fatalf("pinging postgres: %v", err)
	}

	t.Cleanup(func() { _ = client.Disconnect() })
	return client
}

// seedUser inserts a row the way production would: encrypted-email column
// populated, blind index derived from the lowercased email, bcrypt password.
func seedUser(t *testing.T, db pqsql.Client, email, password string) {
	t.Helper()

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hashing password: %v", err)
	}

	if _, err := db.Database().ExecContext(context.Background(), `TRUNCATE users`); err != nil {
		t.Fatalf("truncating users: %v", err)
	}

	_, err = db.Database().ExecContext(context.Background(),
		`INSERT INTO users (name, email, email_bidx, password) VALUES ($1, $2, $3, $4)`,
		"Dyaksa",
		"deadbeef", // stand-in for the AES ciphertext; login never reads it back
		testHasher{}.HashString(strings.ToLower(email)),
		string(hashed),
	)
	if err != nil {
		t.Fatalf("seeding user: %v", err)
	}
}

func newTestRouter(t *testing.T, db pqsql.Client) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)
	l := newTestLogger(t)

	repo := repository.NewUserRepository(db)
	uc := usecase.NewLoginUsecase(repo, testHasher{}, domain.TokenConfig{
		AccessSecret:      "integration-access-secret",
		RefreshSecret:     "integration-refresh-secret",
		AccessExpiryHour:  2,
		RefreshExpiryHour: 168,
	}, 5*time.Second)

	r := gin.New()
	route.Setup(controller.NewLoginController(uc, l), r)
	return r
}

func postLogin(t *testing.T, r *gin.Engine, email, password string) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(domain.LoginRequest{Email: email, Password: password})
	if err != nil {
		t.Fatalf("marshalling request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

type loginEnvelope struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	} `json:"data"`
}

func TestLoginAgainstRealPostgres(t *testing.T) {
	db := newTestDB(t)
	seedUser(t, db, "dyaksa@example.com", "password123")
	r := newTestRouter(t, db)

	rec := postLogin(t, r, "dyaksa@example.com", "password123")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body.String())
	}

	var got loginEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding response: %v (body %s)", err, rec.Body.String())
	}
	if got.Data.AccessToken == "" || got.Data.RefreshToken == "" {
		t.Fatalf("expected both tokens, got %+v", got.Data)
	}

	// The response envelope must never carry the password hash, whatever the
	// entity's own json tags say.
	if bytes.Contains(bytes.ToLower(rec.Body.Bytes()), []byte("password")) {
		t.Fatalf("response leaked a password field: %s", rec.Body.String())
	}
}

// Proves the schema's column names and the repository's scan targets line up:
// a wrong column name or a mis-ordered Scan fails here, not in production.
func TestRepositoryScansEveryColumn(t *testing.T) {
	db := newTestDB(t)
	seedUser(t, db, "dyaksa@example.com", "password123")

	wantBidx := testHasher{}.HashString("dyaksa@example.com")

	user, err := repository.NewUserRepository(db).
		GetUserByEmail(context.Background(), wantBidx)
	if err != nil {
		t.Fatalf("querying user: %v", err)
	}
	if user.ID.String() == "00000000-0000-0000-0000-000000000000" {
		t.Error("id was not scanned; gen_random_uuid() default or scan target is wrong")
	}
	if user.Name != "Dyaksa" {
		t.Errorf("name = %q, want %q", user.Name, "Dyaksa")
	}
	if user.EmailBidx != wantBidx {
		t.Errorf("email_bidx = %q, want %q", user.EmailBidx, wantBidx)
	}
	if !strings.HasPrefix(user.Password, "$2") {
		t.Errorf("password = %q, want a bcrypt hash", user.Password)
	}
}

// A mixed-case email must still find its row. This is the regression test for
// the write path hashing strings.ToLower(email) while HashString does not.
func TestLoginIsCaseInsensitiveOnEmail(t *testing.T) {
	db := newTestDB(t)
	seedUser(t, db, "dyaksa@example.com", "password123")
	r := newTestRouter(t, db)

	rec := postLogin(t, r, "  DYAKSA@Example.COM  ", "password123")
	if rec.Code != http.StatusOK {
		t.Fatalf("mixed-case login failed: status %d, body %s", rec.Code, rec.Body.String())
	}
}

func TestLoginWrongPasswordAgainstRealPostgres(t *testing.T) {
	db := newTestDB(t)
	seedUser(t, db, "dyaksa@example.com", "password123")
	r := newTestRouter(t, db)

	rec := postLogin(t, r, "dyaksa@example.com", "wrong-password")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401; body %s", rec.Code, rec.Body.String())
	}
}

// An absent row must surface as 401, not as a 500 leaking sql.ErrNoRows.
func TestLoginUnknownEmailAgainstRealPostgres(t *testing.T) {
	db := newTestDB(t)
	seedUser(t, db, "dyaksa@example.com", "password123")
	r := newTestRouter(t, db)

	rec := postLogin(t, r, "nobody@example.com", "password123")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401; body %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), sql.ErrNoRows.Error()) {
		t.Fatalf("sql.ErrNoRows leaked to the client: %s", rec.Body.String())
	}
}

// The unique index on email_bidx is what makes GetUserByEmail a single-row
// lookup; without it a duplicate account would silently shadow another.
func TestEmailBidxIsUnique(t *testing.T) {
	db := newTestDB(t)
	seedUser(t, db, "dyaksa@example.com", "password123")

	_, err := db.Database().ExecContext(context.Background(),
		`INSERT INTO users (name, email, email_bidx, password) VALUES ($1, $2, $3, $4)`,
		"Impostor", "deadbeef", testHasher{}.HashString("dyaksa@example.com"), "irrelevant",
	)
	if err == nil {
		t.Fatal("expected the unique index on email_bidx to reject a duplicate")
	}
}
