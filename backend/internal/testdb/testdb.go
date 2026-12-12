// Package testdb provides migrated, isolated Postgres databases for integration tests.
//
// It starts one container per test binary (testcontainers), or uses the server in
// TEST_DATABASE_URL when set (CI). Every test gets its own database, cloned from a
// migrated template.
package testdb

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"roomies/internal/store"
)

var (
	once     sync.Once
	setupErr error
	adminURL string
	template = "tmpl_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	cloneMu  sync.Mutex // Postgres cannot clone one template concurrently
)

// New returns a store on a fresh database.
func New(t testing.TB) *store.Store {
	t.Helper()
	ctx := context.Background()
	once.Do(func() { setupErr = setup(ctx) })
	if setupErr != nil {
		t.Fatalf("test database: %v", setupErr)
	}

	name := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	cloneMu.Lock()
	err := exec(ctx, fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", name, template))
	cloneMu.Unlock()
	if err != nil {
		t.Fatalf("create test database: %v", err)
	}
	s, err := store.Open(ctx, withDatabase(adminURL, name))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		s.Close()
		_ = exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})
	return s
}

func setup(ctx context.Context) error {
	adminURL = os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		// The testcontainers reaper removes the container when the test binary exits.
		c, err := postgres.Run(ctx, "postgres:17-alpine",
			postgres.WithDatabase("roomies"),
			postgres.WithUsername("roomies"),
			postgres.WithPassword("roomies"),
			postgres.BasicWaitStrategies(),
		)
		if err != nil {
			return fmt.Errorf("start postgres: %w", err)
		}
		if adminURL, err = c.ConnectionString(ctx, "sslmode=disable"); err != nil {
			return err
		}
	}
	if err := exec(ctx, "CREATE DATABASE "+template); err != nil {
		return err
	}
	s, err := store.Open(ctx, withDatabase(adminURL, template))
	if err != nil {
		return err
	}
	defer s.Close()
	return s.Migrate(ctx)
}

func exec(ctx context.Context, sql string) error {
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(ctx) }()
	_, err = conn.Exec(ctx, sql)
	return err
}

func withDatabase(raw, name string) string {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	u.Path = "/" + name
	return u.String()
}
