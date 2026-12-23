# Reference design for bookings

These files are the approved base for tasks T01 and T05 to T08. This folder is a separate Go module.

| File | Contents |
| --- | --- |
| `schema.sql` | Tables, the overlap rule, and the room and grade rules |
| `queries.sql` | Search, book, check in, leave, extend, cancel and release |
| `gen/` | Go code that sqlc makes from the two files above |
| `room-types.sql` | Room types, and the maximum time for each grade |
| `seed.sql` | Dummy data: 3 towers, 15 floors and 90 rooms |
| `test-rooms.sql` | A small set of rooms for the tests |
| `booking_test.go` | 19 tests |

The app uses `pgx`. These tests use the small driver `lib/pq`, because it has no other dependencies.

## Run the tests

**Warning:** The tests delete all data in the `public` schema. Use only an empty test database.

```bash
docker run -d --name rooms-test -e POSTGRES_PASSWORD=test -p 5433:5432 postgres:18
cd db/reference
TEST_DATABASE_URL='postgres://postgres:test@localhost:5433/postgres?sslmode=disable' go test -race ./...
```

## Change the queries

Change `queries.sql`, then run `sqlc generate` in this folder.
