package database

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"github.com/amanpreet321/room-booking/db"
)

// Migrate applies the migrations that the database does not have.
// A lock in the database makes sure that two copies of the program do not migrate at the same time.
func Migrate(ctx context.Context, log *slog.Logger, pool *pgxpool.Pool) error {
	files, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		return err
	}
	locker, err := lock.NewPostgresSessionLocker(lock.WithLockTimeout(1, 120)) // try each second, for 2 minutes
	if err != nil {
		return err
	}
	conn := stdlib.OpenDBFromPool(pool)
	defer func() { _ = conn.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, files, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}
	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply the migrations: %w", err)
	}
	for _, r := range results {
		log.InfoContext(ctx, "migration applied", "file", r.Source.Path, "milliseconds", r.Duration.Milliseconds())
	}
	log.InfoContext(ctx, "the database is up to date", "applied", len(results))
	return nil
}

// AddDemoData makes dummy rooms. It refuses to run if the database already has towers.
func AddDemoData(ctx context.Context, log *slog.Logger, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// A second copy of this command waits here, and then finds the towers of the first copy.
	if _, err := tx.Exec(ctx, "lock table towers in exclusive mode"); err != nil {
		return err
	}
	var towers int
	if err := tx.QueryRow(ctx, "select count(*) from towers").Scan(&towers); err != nil {
		return err
	}
	if towers > 0 {
		return fmt.Errorf("the database already has %d towers, so no demo data was added", towers)
	}
	if _, err := tx.Exec(ctx, db.DemoData); err != nil {
		return fmt.Errorf("add the demo data: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.InfoContext(ctx, "demo data added")
	return nil
}
