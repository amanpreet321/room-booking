-- +goose Up
-- The approved booking design from db/reference/schema.sql.

create extension if not exists btree_gist;

create table app_user (
  id    text primary key,
  email text not null unique check (email = lower(email)),
  name  text not null,
  role  text not null default 'employee' check (role in ('employee', 'room_manager', 'admin')),
  grade integer not null default 1 check (grade between 1 and 99)   -- seniority; it sets the booking limits
);

create table towers (
  id        uuid primary key default gen_random_uuid(),
  name      text not null unique,
  time_zone text not null                       -- for example 'Asia/Kolkata'
);

create table floors (
  id          uuid primary key default gen_random_uuid(),
  tower_id    uuid not null references towers (id),
  level       integer not null,                 -- 0 is the ground floor
  name        text not null,
  unique (tower_id, level)
);

create table room_types (
  code        text primary key,                 -- 'conference', 'war_room', ...
  name        text not null
);

-- The longest booking for each room type and grade.
-- The row with the highest min_grade that is not above the grade of the user applies.
-- If no row applies, the user cannot book this room type.
create table booking_limits (
  room_type   text not null references room_types (code),
  min_grade   integer not null check (min_grade between 1 and 99),
  max_minutes integer not null check (max_minutes >= 15),
  primary key (room_type, min_grade)
);

-- +goose StatementBegin
create function max_booking_minutes(p_room_type text, p_grade integer) returns integer
language sql stable as $$
  select max_minutes from booking_limits
  where room_type = p_room_type and min_grade <= p_grade
  order by min_grade desc limit 1
$$;
-- +goose StatementEnd

create table rooms (
  id                  uuid primary key default gen_random_uuid(),
  floor_id            uuid not null references floors (id),
  room_type           text not null references room_types (code),
  code                text not null unique,     -- printed on the door and in the QR code
  name                text not null,
  chair_count         integer not null check (chair_count >= 1),
  capacity            integer not null generated always as (chair_count) stored,
  display_count       integer not null default 0 check (display_count >= 0),
  display_details     text,                     -- for example '1 x 75 inch TV, HDMI and wireless'
  has_voice_equipment boolean not null default false,
  has_video_equipment boolean not null default false,
  status              text not null default 'active' check (status in ('active', 'maintenance', 'retired')),
  unique (floor_id, name)
);

create table bookings (
  id              uuid primary key default gen_random_uuid(),
  room_id         uuid not null references rooms (id),
  organizer_id    text not null references app_user (id),
  title           text not null check (length(title) between 1 and 120),
  attendee_count  integer not null check (attendee_count >= 1),
  starts_at       timestamptz not null,
  ends_at         timestamptz not null,
  status          text not null default 'booked'
                  check (status in ('booked', 'checked_in', 'completed', 'cancelled', 'no_show')),
  checked_in_at   timestamptz,
  check_in_method text check (check_in_method in ('app', 'qr', 'door_screen')),
  ended_at        timestamptz,
  end_reason      text check (end_reason in ('checked_out', 'time_ended', 'cancelled', 'no_show')),
  idempotency_key uuid not null,
  created_at      timestamptz not null default now(),

  unique (organizer_id, idempotency_key),
  constraint booking_minimum_time check (ends_at >= starts_at + interval '15 minutes'),
  constraint booking_check_in_complete check ((checked_in_at is null) = (check_in_method is null)),
  constraint booking_checked_in_has_time check (status <> 'checked_in' or checked_in_at is not null),
  constraint booking_end_complete check (
    (status in ('booked', 'checked_in')) = (ended_at is null) and (ended_at is null) = (end_reason is null)
  ),

  -- The database, not the app, prevents a double booking. Two bookings can touch, but not overlap.
  constraint booking_no_overlap exclude using gist (
    room_id with =,
    tstzrange(starts_at, ends_at, '[)') with &&
  ) where (status in ('booked', 'checked_in'))
);

create index bookings_by_organizer on bookings (organizer_id, starts_at desc);
create index bookings_open_by_time on bookings (status, starts_at, ends_at)
  where status in ('booked', 'checked_in');

-- Rules that need data from the room and the grade of the organizer.
-- +goose StatementBegin
create function enforce_booking_rules() returns trigger language plpgsql as $$
declare
  r record;
  limit_minutes integer;
begin
  select rooms.status, rooms.capacity, rooms.room_type into r
  from rooms
  where rooms.id = new.room_id
  for no key update of rooms;   -- requests for the same room wait in a line, so they do not deadlock

  if r.status <> 'active' then
    raise exception 'The room is not in service' using errcode = '23514', constraint = 'booking_room_active';
  end if;
  if new.attendee_count > r.capacity then
    raise exception 'The room has % chairs', r.capacity using errcode = '23514', constraint = 'booking_fits_room';
  end if;
  select max_booking_minutes(r.room_type, app_user.grade) into limit_minutes
  from app_user where app_user.id = new.organizer_id;
  if limit_minutes is null then
    raise exception 'The grade is too low for this room type' using errcode = '23514', constraint = 'booking_grade_allowed';
  end if;
  if new.ends_at - new.starts_at > make_interval(mins => limit_minutes) then
    raise exception 'The maximum time for this grade is % minutes', limit_minutes using errcode = '23514', constraint = 'booking_maximum_time';
  end if;
  return new;
end $$;
-- +goose StatementEnd

create trigger bookings_rules
  before insert or update of room_id, organizer_id, attendee_count, starts_at, ends_at on bookings
  for each row execute function enforce_booking_rules();
