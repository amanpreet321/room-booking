// Package dbtest gives each test package its own empty PostgreSQL database.
package dbtest

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amanpreet321/room-booking/internal/platform/database"
)

// Run makes a database with all migrations, runs the tests, and then deletes that database.
// It returns the exit code for os.Exit.
func Run(m *testing.M, use func(*pgxpool.Pool) error) int {
	code, err := run(m, use)
	if err != nil {
		fmt.Fprintln(os.Stderr, "test database:", err)
		return 1
	}
	return code
}

func run(m *testing.M, use func(*pgxpool.Pool) error) (code int, err error) {
	ctx := context.Background()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		return 0, fmt.Errorf("TEST_DATABASE_URL is empty. Use `make test`, or set it to a PostgreSQL server for tests")
	}
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		return 0, err
	}
	defer func() { _ = admin.Close(ctx) }()

	name := "test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec(ctx, "create database "+name); err != nil {
		return 0, err
	}
	defer func() {
		if _, dropErr := admin.Exec(ctx, "drop database "+name+" with (force)"); err == nil {
			err = dropErr
		}
	}()

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return 0, err
	}
	cfg.ConnConfig.Database = name
	cfg.MaxConns = 20
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return 0, err
	}
	defer pool.Close()
	if err := database.Migrate(ctx, slog.New(slog.DiscardHandler), pool); err != nil {
		return 0, err
	}
	if err := use(pool); err != nil {
		return 0, err
	}
	return m.Run(), nil
}
