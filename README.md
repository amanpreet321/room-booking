# Room booking

A platform where employees find, book, check in to and leave meeting rooms.

**Status:** in development. See [the tasks](docs/TASKS.md).

## The interesting parts
- PostgreSQL makes a double booking impossible, also when 20 people press "Book" at the same moment.
- A grade sets how long a person can book. A senior developer does not need the title of a manager.
- A room is free again when nobody checks in, or when a meeting ends early.
- Go does the time-critical work. Python does the reports and the forecast, and can never stop a booking.

## Technology
Go, PostgreSQL, Python, React and TypeScript.

## Start the app
You need Go 1.27, uv, Bun 1.5 or later, make and Docker.

If you do not have Docker, set `TEST_DATABASE_URL` to an empty PostgreSQL server. `make test` then uses that server.

```bash
make setup
make demo-data
make dev
```

Then open http://localhost:5173.

## Documents
| Document | Contents |
| --- | --- |
| [System design](docs/SYSTEM-DESIGN.md) | Parts, data, flows, failures and security |
| [Specification](docs/SPEC.md) | Functions and acceptance tests |
| [Decisions](docs/DECISIONS.md) | Technical decisions and their reasons |
| [Tasks](docs/TASKS.md) | The build in small steps |
| [Workflow](WORKFLOW.md) | How this project uses AI agents |
| [Booking design](db/reference/README.md) | Tested SQL and Go code |

All towers, rooms and people in this project are not real.
