-- Queries for sqlc, from db/reference/queries.sql. Each statement is atomic, so two equal requests cannot both succeed.
-- Keep the values of grace_minutes and early_minutes in the booking policy config.

-- name: AvailableRooms :many
-- max_minutes is 0 if the grade of the user cannot book this room type.
select r.id, r.code, r.name, r.room_type, r.capacity, r.display_count, r.display_details,
       r.has_voice_equipment, r.has_video_equipment,
       f.id as floor_id, f.level, f.name as floor_name,
       t.id as tower_id, t.name as tower_name,
       coalesce(max_booking_minutes(r.room_type, sqlc.arg(grade)::int), 0)::int as max_minutes
from rooms r
join floors f on f.id = r.floor_id
join towers t on t.id = f.tower_id
where r.status = 'active'
  and r.capacity >= sqlc.arg(people)::int
  and r.display_count >= sqlc.arg(min_displays)::int
  and (sqlc.narg(tower_id)::uuid is null or f.tower_id = sqlc.narg(tower_id)::uuid)
  and (sqlc.narg(floor_id)::uuid is null or r.floor_id = sqlc.narg(floor_id)::uuid)
  and (sqlc.narg(room_type)::text is null or r.room_type = sqlc.narg(room_type)::text)
  and (not sqlc.arg(needs_voice)::boolean or r.has_voice_equipment)
  and not exists (
    select 1 from bookings b
    where b.room_id = r.id
      and b.status in ('booked', 'checked_in')
      and tstzrange(b.starts_at, b.ends_at, '[)')
          && tstzrange(sqlc.arg(from_time)::timestamptz, sqlc.arg(to_time)::timestamptz, '[)')
  )
order by t.name, f.level, r.capacity, r.name;

-- name: CreateBooking :one
insert into bookings (room_id, organizer_id, title, attendee_count, starts_at, ends_at, idempotency_key)
values ($1, $2, $3, $4, $5, $6, $7)
returning *;

-- name: FindBookingByKey :one
-- Use this after a failed insert, so that a repeated request returns the first booking.
select * from bookings where organizer_id = $1 and idempotency_key = $2;

-- name: CheckIn :execrows
update bookings
set status = 'checked_in', checked_in_at = now(), check_in_method = sqlc.arg(method)::text
where id = sqlc.arg(id) and organizer_id = sqlc.arg(organizer_id) and status = 'booked'
  and now() >= starts_at - make_interval(mins => sqlc.arg(early_minutes)::int)
  and now() < least(ends_at, greatest(starts_at, created_at) + make_interval(mins => sqlc.arg(grace_minutes)::int));

-- name: CheckOut :execrows
-- The remaining time becomes free immediately.
update bookings
set status = 'completed', ended_at = now(), end_reason = 'checked_out'
where id = $1 and organizer_id = $2 and status = 'checked_in';

-- name: Extend :execrows
-- Fails with booking_no_overlap if a later booking exists.
update bookings
set ends_at = sqlc.arg(new_end)::timestamptz
where id = sqlc.arg(id) and organizer_id = sqlc.arg(organizer_id) and status = 'checked_in'
  and ends_at > now() and sqlc.arg(new_end)::timestamptz > ends_at;

-- name: Cancel :execrows
update bookings
set status = 'cancelled', ended_at = now(), end_reason = 'cancelled'
where id = $1 and organizer_id = $2 and status = 'booked';

-- name: ReleaseNoShows :many
-- The worker runs this each minute. It is safe to run two times.
update bookings
set status = 'no_show', ended_at = now(), end_reason = 'no_show'
where status = 'booked'
  and now() >= least(ends_at, greatest(starts_at, created_at) + make_interval(mins => sqlc.arg(grace_minutes)::int))
returning id, room_id, organizer_id;

-- name: CompleteEnded :many
-- The worker runs this each minute. It is safe to run two times.
update bookings
set status = 'completed', ended_at = ends_at, end_reason = 'time_ended'
where status = 'checked_in' and now() >= ends_at
returning id, room_id, organizer_id;
