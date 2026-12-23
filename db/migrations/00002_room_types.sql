-- +goose Up
-- The first room types and limits. An admin can change them later in the app.
insert into room_types (code, name) values
  ('conference', 'Conference room'),
  ('war_room',   'War room'),
  ('huddle',     'Huddle room'),
  ('interview',  'Interview room'),
  ('training',   'Training room'),
  ('phone_booth','Phone booth');

insert into booking_limits (room_type, min_grade, max_minutes) values
  ('conference',  1, 480),      -- 8 hours for all grades
  ('huddle',      1, 120),
  ('interview',   1, 180),
  ('training',    1, 600),
  ('phone_booth', 1, 60),
  ('war_room',    1, 480),      -- 8 hours
  ('war_room',   24, 4320),     -- 3 days
  ('war_room',   28, 20160);    -- 14 days
