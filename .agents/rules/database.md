---
trigger: glob
description: Rules for migrations, queries and the booking tables
globs: "db/**, internal/**/*.go"
---

# Database rules

- Start from `db/reference/schema.sql` and `db/reference/queries.sql`. They have tests.
- Never remove `booking_no_overlap`, or change its condition, without approval.
- Do not search for a free room and then assume that it stays free. Write the booking, and handle the error.
- Change these PostgreSQL errors into clear messages:

| Constraint | HTTP status | Error code |
| --- | --- | --- |
| `booking_no_overlap` | 409 | `ROOM_TAKEN` |
| `booking_fits_room` | 422 | `TOO_MANY_PEOPLE` |
| `booking_maximum_time` | 422 | `TOO_LONG` |
| `booking_grade_allowed` | 403 | `GRADE_TOO_LOW` |
| `booking_minimum_time` | 422 | `TOO_SHORT` |
| `booking_room_active` | 409 | `ROOM_NOT_IN_SERVICE` |

- If an insert fails, search for the idempotency key first. If a booking has this key, return that booking.
- Change the status only with a statement that also examines the old status.
- Write migrations that the old version and the new version of the app can use.
- Never change a migration that is merged. Add a new one.
- Write SQL in `db/queries` and let sqlc make the Go code. Never join user text into a query.
- Give each list a maximum of 100 rows for each page.
