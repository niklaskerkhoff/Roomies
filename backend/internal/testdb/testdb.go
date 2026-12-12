// Package testdb provides migrated, isolated Postgres databases for integration tests.
//
// It uses the server in TEST_DATABASE_URL when set (`make test`, CI), or starts one
// container per test binary (testcontainers). Every test gets its own database, cloned
// from a migrated template.
package testdb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"roomies/internal/store"
	"roomies/migrations"
)

// The server is shared by the test binaries of all packages, so creating and cloning
// the template is serialized with an advisory lock.
const lockKey = 0x726f6f6d

var (
	once     sync.Once
	setupErr error
	adminURL string
	template string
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
	err := locked(ctx, func(conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", name, template))
		return err
	})
	if err != nil {
		t.Fatalf("create test database: %v", err)
	}
	s, err := store.Open(ctx, withDatabase(adminURL, name))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		s.Close()
		conn, err := pgx.Connect(ctx, adminURL)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close(ctx) }()
		_, _ = conn.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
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
	hash, err := migrationsHash()
	if err != nil {
		return err
	}
	// The name depends on the migrations, so a persistent server reuses the template
	// until they change.
	template = "tmpl_" + hash
	return locked(ctx, func(conn *pgx.Conn) error { return createTemplate(ctx, conn) })
}

func createTemplate(ctx context.Context, conn *pgx.Conn) error {
	var exists bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", template).Scan(&exists); err != nil || exists {
		return err
	}
	// Outdated templates and databases of killed test runs.
	rows, err := conn.Query(ctx, `SELECT datname FROM pg_database WHERE datname ~ '^(tmpl|test)_[0-9a-f]{32}'`)
	if err != nil {
		return err
	}
	old, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, name := range old {
		_, _ = conn.Exec(ctx, "DROP DATABASE IF EXISTS "+name) // fails for those still in use
	}

	// Only a completely migrated database gets the final name.
	building := template + "_new"
	for _, sql := range []string{"DROP DATABASE IF EXISTS " + building, "CREATE DATABASE " + building} {
		if _, err := conn.Exec(ctx, sql); err != nil {
			return err
		}
	}
	s, err := store.Open(ctx, withDatabase(adminURL, building))
	if err != nil {
		return err
	}
	err = s.Migrate(ctx)
	s.Close()
	if err != nil {
		return err
	}
	_, err = conn.Exec(ctx, fmt.Sprintf("ALTER DATABASE %s RENAME TO %s", building, template))
	return err
}

func migrationsHash() (string, error) {
	h := sha256.New()
	err := fs.WalkDir(migrations.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		content, err := fs.ReadFile(migrations.FS, path)
		_, _ = fmt.Fprintf(h, "%s %d\n%s", path, len(content), content)
		return err
	})
	return hex.EncodeToString(h.Sum(nil))[:32], err
}

// locked runs fn while no other test binary creates databases.
func locked(ctx context.Context, fn func(conn *pgx.Conn) error) error {
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(ctx) }() // releases the lock
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", int64(lockKey)); err != nil {
		return err
	}
	return fn(conn)
}

func withDatabase(raw, name string) string {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	u.Path = "/" + name
	return u.String()
}
