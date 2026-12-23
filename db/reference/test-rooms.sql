-- A small set of rooms for the tests only.
insert into towers (id, name, time_zone) values
  ('10000000-0000-0000-0000-000000000001', 'Tower A', 'Asia/Kolkata'),
  ('10000000-0000-0000-0000-000000000002', 'Tower B', 'Asia/Kolkata');

insert into floors (id, tower_id, level, name) values
  ('20000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000001', 1, 'Floor 1'),
  ('20000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000001', 2, 'Floor 2'),
  ('20000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000002', 3, 'Floor 3');

insert into rooms (floor_id, room_type, code, name, chair_count, display_count, display_details, has_voice_equipment, has_video_equipment) values
  ('20000000-0000-0000-0000-000000000001', 'conference', 'F1-A', 'Ganga',   12, 2, '2 x 65 inch TV', true,  true),
  ('20000000-0000-0000-0000-000000000001', 'huddle',     'F1-B', 'Yamuna',   4, 1, '1 x 43 inch TV', false, false),
  ('20000000-0000-0000-0000-000000000001', 'phone_booth','F1-C', 'Booth 1',  1, 0, null,             false, false),
  ('20000000-0000-0000-0000-000000000002', 'war_room',   'F2-A', 'Kaveri',  10, 3, '3 x 55 inch monitor', true, true),
  ('20000000-0000-0000-0000-000000000002', 'interview',  'F2-B', 'Narmada',  3, 0, null,             true,  false),
  ('20000000-0000-0000-0000-000000000003', 'training',   'F3-A', 'Godavari',30, 2, '2 x 85 inch TV', true,  true);
