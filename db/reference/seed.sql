-- Dummy data: 3 towers, 5 floors in each tower and 6 rooms on each floor (90 rooms).
-- Run room-types.sql first. A room code such as B-03-04 means Tower B, Floor 3, room 4.
insert into towers (name, time_zone)
select 'Tower ' || letter, 'Asia/Kolkata' from unnest(array['A', 'B', 'C']) as letter;

insert into floors (tower_id, level, name)
select t.id, level, 'Floor ' || level from towers t cross join generate_series(1, 5) as level;

insert into rooms (floor_id, room_type, code, name, chair_count, display_count, display_details, has_voice_equipment, has_video_equipment)
select f.id, r.room_type,
       right(t.name, 1) || '-' || lpad(f.level::text, 2, '0') || '-' || lpad(r.n::text, 2, '0'),
       r.name, r.chairs, r.displays, r.details, r.voice, r.video
from floors f join towers t on t.id = f.tower_id
cross join (values
  (1, 'conference',  'Large conference room', 16, 2, '2 x 75 inch TV',      true,  true),
  (2, 'conference',  'Small conference room',  8, 1, '1 x 65 inch TV',      true,  true),
  (3, 'war_room',    'War room',              10, 3, '3 x 55 inch monitor', true,  true),
  (4, 'huddle',      'Huddle room',            4, 1, '1 x 43 inch TV',      true,  false),
  (5, 'interview',   'Interview room',         3, 0, null,                  true,  false),
  (6, 'phone_booth', 'Phone booth',            1, 0, null,                  false, false)
) as r (n, room_type, name, chairs, displays, details, voice, video);
