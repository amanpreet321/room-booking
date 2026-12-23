# Room booking platform

Employees find, book, check in to and leave rooms in the towers of a company.

## Commands
Task T00 makes these commands. Do not change their names.
- Install the tools: `make setup`
- Start all: `make dev`
- Test all: `make test`
- Examine types and style: `make check`
- Browser tests: `make test-browser`
- Make code from SQL and OpenAPI: `make generate`
- Apply migrations: `make migrate`
- Add dummy rooms to the local database: `make demo-data`
- Test one Go package: `go test ./internal/<package>`
- Test one Python file: `cd insights && uv run pytest <path>`

## Architecture
Read `docs/SYSTEM-DESIGN.md` before you plan a task.
- `cmd/roombooking`: one Go program with the commands `serve`, `work`, `migrate`, `demo-data` and `create-admin`.
- `internal/<module>`: `auth`, `rooms`, `bookings`, `notices`, `audit`, `insights` and `platform`.
- `api/openapi.yaml`: the contract between Go and the screens.
- `web`: React screens.
- `insights`: Python jobs for sample data, reports and the forecast.
- `db/migrations` and `db/queries`: SQL.
- `db/reference`: the approved booking design. Copy from it, but do not change it.

A Go module can use a different module only through its exported service. The API must never call Python.

## Rules
- Read the task in `docs/TASKS.md` and its acceptance tests in `docs/SPEC.md` before you work.
- Never commit on `main`. Work on a task branch, and never merge a pull request.
- Do one task at a time. Keep a change to 300 lines or less, without generated files.
- Examine the user, the role and the owner on the server for each request.
- Put each limit and time in `internal/platform/config` or in the database. Do not write these values in other files.
- Do not add a package that is not in `docs/DECISIONS.md` without approval.
- Do not change an approved test to make it pass.
- Do not write passwords, tokens or cookies in logs or in the repository. The repository is public.
- Use only invented names and data.

## Unusual facts
- PostgreSQL prevents double bookings with the constraint `booking_no_overlap`. A check in the code is not sufficient.
- `role` tells what a user can do. `grade` tells for how long a user can book. Never use one in place of the other.
- `capacity` is a generated column. It always equals `chair_count`.
- A booked room is hidden only for the time that overlaps.
- The database keeps UTC. The screens show the time zone of the tower.
- `db/reference` is a separate Go module. `go test ./...` in the main folder does not run its tests.

## Work is complete when
- All tests pass, and `make check` shows no errors.
- You show the commands and their output.
- You list the items that you did not examine.
