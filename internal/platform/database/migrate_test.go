package database_test

import (
	"errors"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amanpreet321/room-booking/internal/platform/database"
	"github.com/amanpreet321/room-booking/internal/platform/database/dbgen"
	"github.com/amanpreet321/room-booking/internal/platform/database/dbtest"
)

var (
	pool *pgxpool.Pool
	log  = slog.New(slog.DiscardHandler)
)

func TestMain(m *testing.M) {
	os.Exit(dbtest.Run(m, func(p *pgxpool.Pool) error { pool = p; return nil }))
}

func exec(t *testing.T, sql string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql); err != nil {
		t.Fatal(err)
	}
}

func refused(t *testing.T, sql, constraint string) {
	t.Helper()
	_, err := pool.Exec(t.Context(), sql)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != constraint {
		t.Fatalf("got error %v, want constraint %s", err, constraint)
	}
}

func count(t *testing.T, sql string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), sql).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCopiesOfTheProgramCanMigrateTogether(t *testing.T) {
	// Start again from an empty database.
	exec(t, "drop schema public cascade; create schema public")
	errs := make([]error, 4)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = database.Migrate(t.Context(), log, pool) })
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	if got := count(t, "select count(*) from booking_limits"); got != 8 {
		t.Fatalf("got %d limits, want 8", got)
	}
}

func TestDemoDataIsAddedOneTime(t *testing.T) {
	errs := make([]error, 4)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = database.AddDemoData(t.Context(), log, pool) })
	}
	wg.Wait()
	added := 0
	for _, err := range errs {
		if err == nil {
			added++
		} else if !strings.Contains(err.Error(), "already has 3 towers") {
			t.Errorf("unclear error: %v", err)
		}
	}
	if added != 1 {
		t.Fatalf("the data was added %d times, want 1", added)
	}
	if towers, rooms := count(t, "select count(*) from towers"), count(t, "select count(*) from rooms"); towers != 3 || rooms != 90 {
		t.Fatalf("got %d towers and %d rooms, want 3 and 90", towers, rooms)
	}
}

func TestIdentities(t *testing.T) {
	exec(t, "insert into app_user (id, email, name) values ('i1', 'i1@example.com', 'One'), ('i2', 'i2@example.com', 'Two')")
	exec(t, "insert into identities (provider, subject, user_id) values ('google', 's1', 'i1')")
	refused(t, "insert into identities (provider, subject, user_id) values ('google', 's1', 'i2')", "identities_pkey")
	refused(t, "insert into identities (provider, subject, user_id) values ('google', 's2', 'i1')", "identities_provider_user_id_key")
	refused(t, "insert into app_user (id, email, name) values ('i3', 'I1@example.com', 'Three')", "app_user_email_check")
}

func TestAuditRecordsCannotChange(t *testing.T) {
	exec(t, "insert into app_user (id, email, name) values ('a1', 'a1@example.com', 'Admin')")
	actor := "a1"
	err := dbgen.New(pool).AddAuditRecord(t.Context(), dbgen.AddAuditRecordParams{
		ActorID: &actor, Action: "user.grade_changed", TargetType: "user", TargetID: "u9",
		Details: []byte(`{"from": 1, "to": 28}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	refused(t, "update audit_log set details = '{}'", "audit_log_no_change")
	refused(t, "update audit_log set actor_id = null", "audit_log_no_change") // the user still exists
	refused(t, "update audit_log set actor_id = null, action = 'nothing'", "audit_log_no_change")

	// If the user is deleted, the record stays without the name of the user.
	exec(t, "delete from app_user where id = 'a1'")
	if got := count(t, "select count(*) from audit_log where actor_id is null and details ->> 'to' = '28'"); got != 1 {
		t.Fatalf("got %d records, want 1", got)
	}
}

func TestAuthSchema(t *testing.T) {
	exec(t, "insert into app_user (id, email, name) values ('u1', 'u1@example.com', 'User One'), ('u2', 'u2@example.com', 'User Two')")
	if got := count(t, "select count(*) from app_user where id in ('u1', 'u2') and username is null and session_version = 1 and disabled_at is null"); got != 2 {
		t.Fatalf("got %d users with defaults, want 2", got)
	}
	exec(t, "update app_user set username = 'alice' where id = 'u1'")
	refused(t, "update app_user set username = 'alice' where id = 'u2'", "app_user_username_key")
	refused(t, "update app_user set username = 'Alice' where id = 'u2'", "app_user_username_check")
	refused(t, "update app_user set username = '' where id = 'u2'", "app_user_username_check")
	refused(t, "update app_user set session_version = 0 where id = 'u1'", "app_user_session_version_check")

	exec(t, "insert into password_credentials (user_id, password_hash) values ('u1', 'hash1')")
	exec(t, "insert into sessions (token, data, expiry) values ('tok1', '\\x0102', now() + interval '1 hour')")
	exec(t, "insert into auth_attempts (scope, key, window_started_at, failures) values ('account', 'alice', now(), 1), ('ip', '2001:db8::/64', now(), 1)")
	refused(t, "insert into auth_attempts (scope, key, window_started_at, failures) values ('email', 'a@b.c', now(), 1)", "auth_attempts_scope_check")
	refused(t, "insert into auth_attempts (scope, key, window_started_at, failures) values ('account', 'bob', now(), -1)", "auth_attempts_failures_check")

	exec(t, "delete from app_user where id = 'u1'")
	if got := count(t, "select count(*) from password_credentials where user_id = 'u1'"); got != 0 {
		t.Fatalf("got %d credentials after delete, want 0", got)
	}
}
