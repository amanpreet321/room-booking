// Package reference tests the booking design on a real PostgreSQL database.
//
// WARNING: these tests delete all data in the public schema.
//
//	TEST_DATABASE_URL='postgres://...' go test ./...
package reference

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"room-booking/reference/gen"
)

const (
	earlyMinutes = 10
	graceMinutes = 10
	hour         = 60
	day          = 24 * hour
)

var (
	ctx    = context.Background()
	db     *sql.DB
	q      *gen.Queries
	rooms  = map[string]uuid.UUID{}
	floor1 = uuid.MustParse("20000000-0000-0000-0000-000000000001")
	towerB = uuid.MustParse("10000000-0000-0000-0000-000000000002")
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func runFile(name string) {
	text, err := os.ReadFile(name)
	must(err)
	_, err = db.Exec(string(text))
	must(err)
}

func TestMain(m *testing.M) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		panic("set TEST_DATABASE_URL to an empty test database")
	}
	var err error
	db, err = sql.Open("postgres", url)
	must(err)
	db.SetMaxOpenConns(20)
	_, err = db.Exec("drop schema public cascade; create schema public")
	must(err)
	for _, name := range []string{"schema.sql", "room-types.sql", "test-rooms.sql"} {
		runFile(name)
	}
	_, err = db.Exec(`insert into app_user (id, email, name, grade) values
		('u1', 'a@example.com', 'A', 20), ('u2', 'b@example.com', 'B', 20),
		('g24', 'c@example.com', 'C', 24), ('g28', 'd@example.com', 'D', 28)`)
	must(err)
	rows, err := db.Query("select code, id from rooms")
	must(err)
	for rows.Next() {
		var code string
		var id uuid.UUID
		must(rows.Scan(&code, &id))
		rooms[code] = id
	}
	must(rows.Err())
	q = gen.New(db)
	os.Exit(m.Run())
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
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func booking(user, room string, from, to time.Time) gen.CreateBookingParams {
	return gen.CreateBookingParams{
		RoomID: rooms[room], OrganizerID: user, Title: "Team meeting", AttendeeCount: 1,
		StartsAt: from, EndsAt: to, IdempotencyKey: uuid.New(),
	}
}

func book(t *testing.T, p gen.CreateBookingParams) uuid.UUID {
	t.Helper()
	b, err := q.CreateBooking(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	return b.ID
}

func refused(t *testing.T, err error, constraint string) {
	t.Helper()
	var pgErr *pq.Error
	if !errors.As(err, &pgErr) || pgErr.Constraint != constraint {
		t.Fatalf("got error %v, want constraint %s", err, constraint)
	}
}

func bookingRefused(t *testing.T, p gen.CreateBookingParams, constraint string) {
	t.Helper()
	_, err := q.CreateBooking(ctx, p)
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
	n, err := q.CheckIn(ctx, gen.CheckInParams{
		ID: id, OrganizerID: user, Method: "qr", EarlyMinutes: earlyMinutes, GraceMinutes: graceMinutes,
	})
	changed(t, n, err, want)
}

func available(t *testing.T, from, to time.Time, change func(*gen.AvailableRoomsParams)) []string {
	t.Helper()
	p := gen.AvailableRoomsParams{FromTime: from, ToTime: to, People: 1, Grade: 20}
	if change != nil {
		change(&p)
	}
	found, err := q.AvailableRooms(ctx, p)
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

func TestTwentyRequestsMakeOneBooking(t *testing.T) {
	at := clock(t)
	errs := make([]error, 20)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = q.CreateBooking(ctx, booking("u1", "F1-A", at(60), at(120)))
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

func TestBookedRoomIsHiddenForTheOverlapOnly(t *testing.T) {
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

func TestCapacityEqualsChairs(t *testing.T) {
	at := clock(t)
	p := booking("u1", "F1-B", at(60), at(90))
	p.AttendeeCount = 5
	bookingRefused(t, p, "booking_fits_room")
	p.AttendeeCount = 4
	book(t, p)
	onlyRooms(t, available(t, at(200), at(230), func(p *gen.AvailableRoomsParams) { p.People = 13 }), "F3-A")
}

func TestFilters(t *testing.T) {
	at := clock(t)
	onlyRooms(t, available(t, at(60), at(90), func(p *gen.AvailableRoomsParams) {
		p.RoomType = sql.NullString{String: "war_room", Valid: true}
		p.MinDisplays, p.NeedsVoice = 3, true
	}), "F2-A")
	onlyRooms(t, available(t, at(60), at(90), func(p *gen.AvailableRoomsParams) {
		p.FloorID = uuid.NullUUID{UUID: floor1, Valid: true}
		p.NeedsVoice = true
	}), "F1-A")
	onlyRooms(t, available(t, at(60), at(90), func(p *gen.AvailableRoomsParams) {
		p.TowerID = uuid.NullUUID{UUID: towerB, Valid: true}
	}), "F3-A")
}

func TestEachRoomTypeHasAMaximumTime(t *testing.T) {
	at := clock(t)
	bookingRefused(t, booking("u1", "F1-C", at(60), at(125)), "booking_maximum_time")
	book(t, booking("u1", "F1-A", at(60), at(60+8*hour)))
}

func TestGradeSetsTheMaximumTimeForAWarRoom(t *testing.T) {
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
	found, err := q.AvailableRooms(ctx, gen.AvailableRoomsParams{
		FromTime: at(60), ToTime: at(90), Grade: 28, RoomType: sql.NullString{String: "war_room", Valid: true},
	})
	if err != nil || len(found) != 1 || found[0].MaxMinutes != 14*day {
		t.Fatalf("search does not show the limit for the grade: %v %v", found, err)
	}
}

func TestGradeBelowTheFirstLimitCannotBook(t *testing.T) {
	at := clock(t)
	exec(t, "update booking_limits set min_grade = 25 where room_type = 'training'")
	defer exec(t, "update booking_limits set min_grade = 1 where room_type = 'training'")
	bookingRefused(t, booking("g24", "F3-A", at(60), at(120)), "booking_grade_allowed")
	book(t, booking("g28", "F3-A", at(60), at(120)))
}

func TestLowerGradeKeepsItsBookingsButCannotExtend(t *testing.T) {
	at := clock(t)
	id := book(t, booking("g24", "F2-A", at(0), at(day)))
	exec(t, "update app_user set grade = 5 where id = 'g24'")
	defer exec(t, "update app_user set grade = 24 where id = 'g24'")
	checkIn(t, id, "g24", 1)
	_, err := q.Extend(ctx, gen.ExtendParams{ID: id, OrganizerID: "g24", NewEnd: at(day + hour)})
	refused(t, err, "booking_maximum_time")
	n, err := q.CheckOut(ctx, gen.CheckOutParams{ID: id, OrganizerID: "g24"})
	changed(t, n, err, 1)
}

func TestRoomInMaintenance(t *testing.T) {
	at := clock(t)
	exec(t, "update rooms set status = 'maintenance' where code = 'F1-B'")
	defer exec(t, "update rooms set status = 'active' where code = 'F1-B'")
	isFree(t, "F1-B", at(60), at(90), false)
	bookingRefused(t, booking("u1", "F1-B", at(60), at(90)), "booking_room_active")
}

func TestSameKeyMakesOneBooking(t *testing.T) {
	at := clock(t)
	p := booking("u1", "F1-A", at(60), at(90))
	first := book(t, p)
	p.RoomID = rooms["F1-B"]
	bookingRefused(t, p, "bookings_organizer_id_idempotency_key_key")
	found, err := q.FindBookingByKey(ctx, gen.FindBookingByKeyParams{OrganizerID: "u1", IdempotencyKey: p.IdempotencyKey})
	if err != nil || found.ID != first {
		t.Fatalf("got %v (error %v), want %v", found.ID, err, first)
	}
}

func TestCheckInObeysTheWindowAndTheOwner(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(30), at(90)))
	checkIn(t, id, "u1", 0) // too early
	moveInTime(t, id, -25)
	checkIn(t, id, "u2", 0) // a different user
	checkIn(t, id, "u1", 1)
	checkIn(t, id, "u1", 0) // the second time
}

func TestEarlyCheckOutMakesTheRoomFree(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(0), at(60)))
	checkIn(t, id, "u1", 1)
	isFree(t, "F1-A", at(5), at(35), false)
	n, err := q.CheckOut(ctx, gen.CheckOutParams{ID: id, OrganizerID: "u1"})
	changed(t, n, err, 1)
	isFree(t, "F1-A", at(5), at(35), true)
	book(t, booking("u2", "F1-A", at(5), at(35)))
}

func TestWorkerReleasesARoomWithoutCheckIn(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(0), at(60)))
	release := func(want int) {
		t.Helper()
		released, err := q.ReleaseNoShows(ctx, graceMinutes)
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
	released, err := q.ReleaseNoShows(ctx, graceMinutes)
	changed(t, int64(len(released)), err, 0)
	checkIn(t, id, "u1", 1)
}

func TestWorkerCompletesAnEndedBooking(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(0), at(30)))
	checkIn(t, id, "u1", 1)
	moveInTime(t, id, -31)
	ended, err := q.CompleteEnded(ctx)
	changed(t, int64(len(ended)), err, 1)
}

func TestExtendOnlyIfTheRoomStaysFree(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(0), at(30)))
	checkIn(t, id, "u1", 1)
	n, err := q.Extend(ctx, gen.ExtendParams{ID: id, OrganizerID: "u1", NewEnd: at(45)})
	changed(t, n, err, 1)
	book(t, booking("u2", "F1-A", at(60), at(90)))
	_, err = q.Extend(ctx, gen.ExtendParams{ID: id, OrganizerID: "u1", NewEnd: at(75)})
	refused(t, err, "booking_no_overlap")
}

func TestOnlyTheOrganizerCanCancel(t *testing.T) {
	at := clock(t)
	id := book(t, booking("u1", "F1-A", at(60), at(120)))
	n, err := q.Cancel(ctx, gen.CancelParams{ID: id, OrganizerID: "u2"})
	changed(t, n, err, 0)
	n, err = q.Cancel(ctx, gen.CancelParams{ID: id, OrganizerID: "u1"})
	changed(t, n, err, 1)
	isFree(t, "F1-A", at(60), at(120), true)
}

func TestDummyDataMakes90RoomsIn3Towers(t *testing.T) {
	seed, err := os.ReadFile("seed.sql")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("truncate bookings, rooms, floors, towers;" + string(seed)); err != nil {
		t.Fatal(err)
	}
	var roomCount, towerCount int
	err = tx.QueryRow("select count(*), count(distinct f.tower_id) from rooms r join floors f on f.id = r.floor_id").Scan(&roomCount, &towerCount)
	if err != nil || roomCount != 90 || towerCount != 3 {
		t.Fatalf("got %d rooms in %d towers (error %v)", roomCount, towerCount, err)
	}
}
