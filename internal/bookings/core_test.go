package bookings

import (
	"context"
	"errors"
	"os"
	"slices"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amanpreet321/room-booking/internal/platform/database/dbgen"
	"github.com/amanpreet321/room-booking/internal/platform/database/dbtest"
)

// These tests come from db/reference/booking_test.go. They prove the booking rules in the real migrations.

const (
	earlyMinutes = 10
	graceMinutes = 10
	hour         = 60
	day          = 24 * hour
)

var (
	db     *pgxpool.Pool
	q      *dbgen.Queries
	rooms  = map[string]uuid.UUID{}
	floor1 = uuid.MustParse("20000000-0000-0000-0000-000000000001")
	towerB = uuid.MustParse("10000000-0000-0000-0000-000000000002")
)

func TestMain(m *testing.M) {
	os.Exit(dbtest.Run(m, func(pool *pgxpool.Pool) error {
		ctx := context.Background()
		db, q = pool, dbgen.New(pool)
		sql, err := os.ReadFile("testdata/rooms.sql")
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, string(sql)); err != nil {
			return err
		}
		_, err = db.Exec(ctx, `insert into app_user (id, email, name, grade) values
			('u1', 'a@example.com', 'A', 20), ('u2', 'b@example.com', 'B', 20),
			('g24', 'c@example.com', 'C', 24), ('g28', 'd@example.com', 'D', 28)`)
		if err != nil {
			return err
		}
		rows, err := db.Query(ctx, "select code, id from rooms")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var code string
			var id uuid.UUID
			if err := rows.Scan(&code, &id); err != nil {
				return err
			}
			rooms[code] = id
		}
		return rows.Err()
	}))
}

// clock gives times that are relative to one fixed moment, so that equal times are exactly equal.
// It also removes the bookings of the test before.
func clock(t *testing.T) func(minutes int) time.Time {
	t.Helper()
	exec(t, "delete from bookings")
	base := time.Now().Truncate(time.Microsecond)
	return func(minutes int) time.Time { return base.Add(time.Duration(minutes) * time.Minute) }
}

func exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

// restore runs after the test, when the context of the test has ended.
func restore(t *testing.T, query string) {
	t.Helper()
	if _, err := db.Exec(context.WithoutCancel(t.Context()), query); err != nil {
		t.Error(err)
	}
}

func booking(user, room string, from, to time.Time) dbgen.CreateBookingParams {
	return dbgen.CreateBookingParams{
		RoomID: rooms[room], OrganizerID: user, Title: "Team meeting", AttendeeCount: 1,
		StartsAt: from, EndsAt: to, IdempotencyKey: uuid.New(),
	}
}

func book(t *testing.T, p dbgen.CreateBookingParams) uuid.UUID {
	t.Helper()
	b, err := q.CreateBooking(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	return b.ID
}

func refused(t *testing.T, err error, constraint string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != constraint {
		t.Fatalf("got error %v, want constraint %s", err, constraint)
	}
}

func bookingRefused(t *testing.T, p dbgen.CreateBookingParams, constraint string) {
	t.Helper()
	_, err := q.CreateBooking(t.Context(), p)
	refused(t, err, constraint)
}

func changed(t *testing.T, got int64, err error, want int64) {
	t.Helper()
	if err != nil || got != want {
		t.Fatalf("changed %d rows (error %v), want %d", got, err, want)
	}
}

func checkIn(t *testing.T, id uuid.UUID, user string, want int64) {
	t.Helper()
	n, err := q.CheckIn(t.Context(), dbgen.CheckInParams{
		ID: id, OrganizerID: user, Method: "qr", EarlyMinutes: earlyMinutes, GraceMinutes: graceMinutes,
	})
	changed(t, n, err, want)
}

func available(t *testing.T, from, to time.Time, change func(*dbgen.AvailableRoomsParams)) []string {
	t.Helper()
	p := dbgen.AvailableRoomsParams{FromTime: from, ToTime: to, People: 1, Grade: 20}
	if change != nil {
		change(&p)
	}
	found, err := q.AvailableRooms(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	codes := []string{}
	for _, r := range found {
		codes = append(codes, r.Code)
	}
	return codes
}

func isFree(t *testing.T, room string, from, to time.Time, want bool) {
	t.Helper()
	if got := slices.Contains(available(t, from, to, nil), room); got != want {
		t.Fatalf("room %s free: got %v, want %v", room, got, want)
	}
}

func onlyRooms(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("got rooms %v, want %v", got, want)
	}
}

// moveInTime changes the times of a booking, to test the clock rules without a delay.
func moveInTime(t *testing.T, id uuid.UUID, minutes int) {
	t.Helper()
	exec(t, `update bookings set starts_at = starts_at + $2 * interval '1 minute',
		ends_at = ends_at + $2 * interval '1 minute',
		created_at = created_at + $2 * interval '1 minute' where id = $1`, id, minutes)
}

func TestAT07_TwentyRequestsMakeOneBooking(t *testing.T) {
	at := clock(t)
	errs := make([]error, 20)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = q.CreateBooking(t.Context(), booking("u1", "F1-A", at(60), at(120)))
		})
	}
	wg.Wait()
	made := 0
	for _, err := range errs {
		if err == nil {
			made++
			continue
		}
		refused(t, err, "booking_no_overlap")
	}
	if made != 1 {
		t.Fatalf("made %d bookings, want 1", made)
	}
}

func TestAT01_AT02_BookedRoomIsHiddenForTheOverlapOnly(t *testing.T) {
	at := clock(t)
	book(t, booking("u1", "F1-A", at(60), at(120)))
	isFree(t, "F1-A", at(90), at(150), false)
	isFree(t, "F1-A", at(120), at(180), true)
	isFree(t, "F1-A", at(0), at(60), true)
}

func TestBookingsCanTouchButNotOverlap(t *testing.T) {
	at := clock(t)
	book(t, booking("u1", "F1-A", at(60), at(120)))
	book(t, booking("u2", "F1-A", at(120), at(180)))
	bookingRefused(t, booking("u2", "F1-A", at(100), at(130)), "booking_no_overlap")
}

func TestAT04_AT08_CapacityEqualsChairs(t *testing.T) {
	at := clock(t)
	p := booking("u1", "F1-B", at(60), at(90))
	p.AttendeeCount = 5
	bookingRefused(t, p, "booking_fits_room")
	p.AttendeeCount = 4
	book(t, p)
	onlyRooms(t, available(t, at(200), at(230), func(p *dbgen.AvailableRoomsParams) { p.People = 13 }), "F3-A")
}

func TestAT03_AT05_AT34_Filters(t *testing.T) {
	at := clock(t)
	onlyRooms(t, available(t, at(60), at(90), func(p *dbgen.AvailableRoomsParams) {
		p.RoomType = new("war_room")
		p.MinDisplays, p.NeedsVoice = 3, true
	}), "F2-A")
	onlyRooms(t, available(t, at(60), at(90), func(p *dbgen.AvailableRoomsParams) {
		p.FloorID = &floor1
		p.NeedsVoice = true
	}), "F1-A")
	onlyRooms(t, available(t, at(60), at(90), func(p *dbgen.AvailableRoomsParams) {
		p.TowerID = &towerB
	}), "F3-A")
}

func TestAT09_EachRoomTypeHasAMaximumTime(t *testing.T) {
	at := clock(t)
	bookingRefused(t, booking("u1", "F1-C", at(60), at(125)), "booking_maximum_time")
	book(t, booking("u1", "F1-A", at(60), at(60+8*hour)))
}

func TestAT32_GradeSetsTheMaximumTimeForAWarRoom(t *testing.T) {
	at := clock(t)
	start := at(60)
	for _, c := range []struct {
		user             string
		allowed, tooLong int
	}{
		{"u1", 8 * hour, 9 * hour},  // grade 20
		{"g24", 3 * day, 4 * day},   // grade 24
		{"g28", 14 * day, 15 * day}, // grade 28
	} {
		bookingRefused(t, booking(c.user, "F2-A", start, start.Add(time.Duration(c.tooLong)*time.Minute)), "booking_maximum_time")
		book(t, booking(c.user, "F2-A", start, start.Add(time.Duration(c.allowed)*time.Minute)))
		exec(t, "delete from bookings")
	}
	found, err := q.AvailableRooms(t.Context(), dbgen.AvailableRoomsParams{
		FromTime: at(60), ToTime: at(90), Grade: 28, RoomType: new("war_room"),
	})
	if err != nil || len(found) != 1 || found[0].MaxMinutes != 14*day {
		t.Fatalf("search does not show the limit for the grade: %v %v", found, err)
	}
}

func TestAT32_NewOrganizerMustObeyTheirOwnLimit(t *testing.T) {
	at := clock(t)
	id := book(t, booking("g28", "F2-A", at(60), at(14*day)))
	_, err := db.Exec(t.Context(), "update bookings set organizer_id = 'u1' where id = $1", id)
	refused(t, err, "booking_maximum_time")
}

func TestGradeBelowTheFirstLimitCannotBook(t *testing.T) {
	at := clock(t)
	exec(t, "update booking_limits set min_grade = 25 where room_type = 'training'")
	t.Cleanup(func() { restore(t, "update booking_limits set min_grade = 1 where room_type = 'training'") })
	bookingRefused(t, booking("g24", "F3-A", at(60), at(120)), "booking_grade_allowed")
	book(t, booking("g28", "F3-A", at(60), at(120)))
}

func TestLowerGradeKeepsItsBookingsButCannotExtend(t *testing.T) {
	at := clock(t)
	id := book(t, booking("g24", "F2-A", at(0), at(day)))
	exec(t, "update app_user set grade = 5 where id = 'g24'")
	t.Cleanup(func() { restore(t, "update app_user set grade = 24 where id = 'g24'") })
	checkIn(t, id, "g24", 1)
	_, err := q.Extend(t.Context(), dbgen.ExtendParams{ID: id, OrganizerID: "g24", NewEnd: at(day + hour)})
	refused(t, err, "booking_maximum_time")
	n, err := q.CheckOut(t.Context(), dbgen.CheckOutParams{ID: id, OrganizerID: "g24"})
	changed(t, n, err, 1)
}

func TestAT06_RoomInMaintenance(t *testing.T) {
	at := clock(t)
	exec(t, "update rooms set status = 'maintenance' where code = 'F1-B'")
	t.Cleanup(func() { restore(t, "update rooms set status = 'active' where code = 'F1-B'") })
	isFree(t, "F1-B", at(60), at(90), false)
	bookingRefused(t, booking("u1", "F1-B", at(60), at(90)), "booking_room_active")
}

func TestAT10_SameKeyMakesOneBooking(t *testing.T) {
	at := clock(t)
	p := booking("u1", "F1-A", at(60), at(90))
	first := book(t, p)
	p.RoomID = rooms["F1-B"]
	bookingRefused(t, p, "bookings_organizer_id_idempotency_key_key")
	found, err := q.FindBookingByKey(t.Context(), dbgen.FindBookingByKeyParams{OrganizerID: "u1", IdempotencyKey: p.IdempotencyKey})
	if err != nil || found.ID != first {
		t.Fatalf("got %v (error %v), want %v", found.ID, err, first)
	}
}

func TestAT13_AT15_CheckInObeysTheWindowAndTheOwner(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(30), at(90)))
	checkIn(t, id, "u1", 0) // too early
	moveInTime(t, id, -25)
	checkIn(t, id, "u2", 0) // a different user
	checkIn(t, id, "u1", 1)
	checkIn(t, id, "u1", 0) // the second time
}

func TestAT17_EarlyCheckOutMakesTheRoomFree(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(0), at(60)))
	checkIn(t, id, "u1", 1)
	isFree(t, "F1-A", at(5), at(35), false)
	n, err := q.CheckOut(t.Context(), dbgen.CheckOutParams{ID: id, OrganizerID: "u1"})
	changed(t, n, err, 1)
	isFree(t, "F1-A", at(5), at(35), true)
	book(t, booking("u2", "F1-A", at(5), at(35)))
}

func TestAT16_WorkerReleasesARoomWithoutCheckIn(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(0), at(60)))
	release := func(want int) {
		t.Helper()
		released, err := q.ReleaseNoShows(t.Context(), graceMinutes)
		changed(t, int64(len(released)), err, int64(want))
	}
	release(0)
	moveInTime(t, id, -11)
	checkIn(t, id, "u1", 0) // too late
	release(1)
	release(0) // safe to repeat
	isFree(t, "F1-A", at(1), at(40), true)
}

func TestLateBookingGetsTheFullGraceTime(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(-30), at(60)))
	released, err := q.ReleaseNoShows(t.Context(), graceMinutes)
	changed(t, int64(len(released)), err, 0)
	checkIn(t, id, "u1", 1)
}

func TestAT18_WorkerCompletesAnEndedBooking(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(0), at(30)))
	checkIn(t, id, "u1", 1)
	moveInTime(t, id, -31)
	ended, err := q.CompleteEnded(t.Context())
	changed(t, int64(len(ended)), err, 1)
}

func TestAT19_ExtendOnlyIfTheRoomStaysFree(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(0), at(30)))
	checkIn(t, id, "u1", 1)
	n, err := q.Extend(t.Context(), dbgen.ExtendParams{ID: id, OrganizerID: "u1", NewEnd: at(45)})
	changed(t, n, err, 1)
	book(t, booking("u2", "F1-A", at(60), at(90)))
	_, err = q.Extend(t.Context(), dbgen.ExtendParams{ID: id, OrganizerID: "u1", NewEnd: at(75)})
	refused(t, err, "booking_no_overlap")
}

func TestAT20_OnlyTheOrganizerCanCancel(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(60), at(120)))
	n, err := q.Cancel(t.Context(), dbgen.CancelParams{ID: id, OrganizerID: "u2"})
	changed(t, n, err, 0)
	n, err = q.Cancel(t.Context(), dbgen.CancelParams{ID: id, OrganizerID: "u1"})
	changed(t, n, err, 1)
	isFree(t, "F1-A", at(60), at(120), true)
}
