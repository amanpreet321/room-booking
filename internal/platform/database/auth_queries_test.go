package database_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/amanpreet321/room-booking/internal/platform/database/dbgen"
)

func TestRecordAuthAttemptConcurrency(t *testing.T) {
	q := dbgen.New(pool)
	const (
		key   = "concurrent-user"
		total = 20
	)
	var (
		allowed atomic.Int32
		wg      sync.WaitGroup
		errs    = make([]error, total)
	)
	for i := range total {
		wg.Go(func() {
			row, err := q.RecordAuthAttempt(t.Context(), dbgen.RecordAuthAttemptParams{
				Scope:         "account",
				Key:           key,
				WindowSeconds: 900,
				MaxAttempts:   5,
				BlockSeconds:  900,
			})
			if err != nil {
				errs[i] = err
				return
			}
			if row.Allowed {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := allowed.Load(); got != 5 {
		t.Fatalf("got %d allowed attempts, want 5", got)
	}
	if got := count(t, "select failures from auth_attempts where scope = 'account' and key = 'concurrent-user'"); got != total {
		t.Fatalf("got %d failures, want %d", got, total)
	}
}

func TestAuthAttemptBlockRefundAndClear(t *testing.T) {
	q := dbgen.New(pool)
	const key = "block-user"
	record := func() dbgen.RecordAuthAttemptRow {
		t.Helper()
		row, err := q.RecordAuthAttempt(t.Context(), dbgen.RecordAuthAttemptParams{
			Scope:         "account",
			Key:           key,
			WindowSeconds: 900,
			MaxAttempts:   5,
			BlockSeconds:  900,
		})
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	var blockedAt *time.Time
	for i := 1; i <= 5; i++ {
		row := record()
		if !row.Allowed {
			t.Fatalf("attempt %d was refused, want allowed", i)
		}
		if i == 5 {
			blockedAt = row.BlockedUntil
			if blockedAt == nil {
				t.Fatal("attempt 5 did not set blocked_until")
			}
		}
	}
	// Attempt 6 is refused, increases failures to 6, and keeps blocked_until fixed.
	sixth := record()
	if sixth.Allowed || sixth.Failures != 6 || sixth.BlockedUntil == nil || !sixth.BlockedUntil.Equal(*blockedAt) {
		t.Fatalf("attempt 6 got %+v, want allowed=false failures=6 blocked_until=%v", sixth, blockedAt)
	}

	// Two refunds drop failures from 6 to 4 and clear blocked_until, so the next attempt is allowed.
	for range 2 {
		if _, err := q.RefundAuthAttempt(t.Context(), dbgen.RefundAuthAttemptParams{
			Scope: "account", Key: key, MaxAttempts: 5,
		}); err != nil {
			t.Fatal(err)
		}
	}
	afterRefund := record()
	if !afterRefund.Allowed || afterRefund.Failures != 5 || afterRefund.BlockedUntil == nil {
		t.Fatalf("after refund got %+v, want allowed=true failures=5 blocked_until set", afterRefund)
	}

	// Once blocked_until has passed, the next attempt starts a fresh window and is allowed.
	exec(t, "update auth_attempts set blocked_until = now() - interval '1 second' where scope = 'account' and key = 'block-user'")
	afterBlock := record()
	if !afterBlock.Allowed || afterBlock.Failures != 1 || afterBlock.BlockedUntil != nil {
		t.Fatalf("after block expiry got %+v, want allowed=true failures=1 blocked_until=nil", afterBlock)
	}

	// ClearAuthAttempt deletes the row.
	if err := q.ClearAuthAttempt(t.Context(), dbgen.ClearAuthAttemptParams{Scope: "account", Key: key}); err != nil {
		t.Fatal(err)
	}
	if got := count(t, "select count(*) from auth_attempts where scope = 'account' and key = 'block-user'"); got != 0 {
		t.Fatalf("got %d rows after clear, want 0", got)
	}
}

func TestUserSessionVersionBumps(t *testing.T) {
	q := dbgen.New(pool)
	username := "veruser"
	user, err := q.CreateUser(t.Context(), dbgen.CreateUserParams{
		ID: "vu1", Email: "vu1@example.com", Username: &username, Name: "Version User", Role: "employee", Grade: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if user.SessionVersion != 1 {
		t.Fatalf("initial session_version = %d, want 1", user.SessionVersion)
	}

	disabled, err := q.DisableUser(t.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if disabled.DisabledAt == nil || disabled.SessionVersion != 2 {
		t.Fatalf("after disable got disabled_at=%v version=%d, want non-nil and 2", disabled.DisabledAt, disabled.SessionVersion)
	}

	enabled, err := q.EnableUser(t.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if enabled.DisabledAt != nil || enabled.SessionVersion != 3 {
		t.Fatalf("after enable got disabled_at=%v version=%d, want nil and 3", enabled.DisabledAt, enabled.SessionVersion)
	}

	if err := q.SetPasswordCredential(t.Context(), dbgen.SetPasswordCredentialParams{
		UserID: user.ID, PasswordHash: "newhash",
	}); err != nil {
		t.Fatal(err)
	}
	afterPw, err := q.GetUserByID(t.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterPw.SessionVersion != 4 {
		t.Fatalf("after password change got version=%d, want 4", afterPw.SessionVersion)
	}
}
