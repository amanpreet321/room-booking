# System design: room booking platform

This document tells you how the parts of the system work together. [SPEC.md](SPEC.md) tells you what the system does. [DECISIONS.md](DECISIONS.md) tells you why.

## 1. Summary

| Question | Answer |
| --- | --- |
| Who uses it? | Employees of a company with many towers, floors and rooms |
| What is the difficult problem? | Two people must never get the same room at the same time |
| How do we solve it? | PostgreSQL refuses the second booking, not the app code |
| Go | The API, the rules, the sign-in and the background jobs |
| Python | Sample data, room use reports, the demand forecast and load tests |
| TypeScript | The screens only, because browsers cannot run Go or Python well |
| Peak load target | 70 requests each second, 500 rooms and 1,000,000 bookings |

## 2. The parts

```mermaid
flowchart TB
  B["Browser: phone, tablet, computer<br/>React"] -->|HTTPS| A
  A["Go: serve<br/>API and static files"] --> D[(PostgreSQL)]
  W["Go: work<br/>timed jobs and email"] --> D
  P["Python: insights<br/>runs each night"] -->|"reads a view, writes results"| D
  A <-->|sign-in| G["Google"]
  W --> E["Email service"]
```

| Part | Language | Job | If it stops |
| --- | --- | --- | --- |
| `serve` | Go | API, sign-in and static files | Users cannot use the app. Start one more copy |
| `work` | Go | Release rooms, end bookings and send email | Booking continues. Release is late, then catches up |
| `insights` | Python | Reports and forecast, one time each night | Booking continues. Reports show the date of the old data |
| PostgreSQL | SQL | All data, the booking rules and the job queue | All parts stop. Restore from the backup |

`serve` and `work` are one Go program with two commands. They use the same code and the same version.

**Python is never in the path of a booking.** A slow or failed Python job cannot stop an employee who needs a room.

## 3. Why these languages

| Work | Language | Reason |
| --- | --- | --- |
| Many short requests at the same time | Go | Low memory, simple concurrency and one file to deploy |
| Timed jobs near the data rules | Go | They use the same code as the API |
| Tables, statistics and forecasts | Python | Polars and scikit-learn do this work well |
| Simulated employees for tests | Python | Locust describes a user in a few lines |
| Screens | TypeScript | The browser needs it |

## 4. Folders

```text
cmd/roombooking/     Go program: serve, work, migrate, demo-data, create-admin
internal/
  auth/              sessions, passwords, Google sign-in, roles
  rooms/             towers, floors, rooms and search
  bookings/          book, check in, extend, leave, cancel, release
  notices/           reminders by email
  audit/             who changed what
  insights/          reads the results of the Python job
  platform/          config, database, logs and HTTP helpers
api/openapi.yaml     the contract between Go and the screens
db/migrations/       SQL migrations
db/queries/          SQL that sqlc changes into Go code
db/reference/        approved booking design, with tests
web/                 React screens
insights/            Python package: simulate, report, forecast
tests/browser/       Playwright
tests/load/          Locust
```

## 5. Data

```mermaid
erDiagram
  towers ||--o{ floors : has
  floors ||--o{ rooms : has
  room_types ||--o{ rooms : describes
  room_types ||--o{ booking_limits : "has a limit for each grade"
  rooms ||--o{ bookings : receives
  app_user ||--o{ bookings : makes
  app_user ||--o{ identities : "signs in with"
  app_user {
    text id
    text role
    int grade
  }
  booking_limits {
    text room_type
    int min_grade
    int max_minutes
  }
  rooms {
    text code
    int chair_count
    int capacity
    int display_count
    bool has_voice_equipment
  }
  bookings {
    timestamptz starts_at
    timestamptz ends_at
    text status
    uuid idempotency_key
  }
```

The SQL is in [`db/reference/schema.sql`](../db/reference/schema.sql).

### Role and grade are different

| | Role | Grade |
| --- | --- | --- |
| Question | What can this user **do**? | For **how long** can this user book? |
| Values | `employee`, `room_manager`, `admin` | A number from 1 to 99 |
| Example | An admin can change users | Grade 28 can book a war room for 14 days |

A senior developer with grade 28 can book a war room for 14 days. This person does not need the job title or the role of a manager.

The limits are rows in `booking_limits`. An admin can change them without new code:

| Room type | Grade | Maximum time |
| --- | --- | --- |
| War room | 1 and above | 8 hours |
| War room | 24 and above | 3 days |
| War room | 28 and above | 14 days |

The row with the highest `min_grade` that the user reaches applies. If no row applies, the user cannot book that room type.

## 6. Important flows

### Book a room

```mermaid
sequenceDiagram
  participant U as Browser
  participant A as Go API
  participant D as PostgreSQL
  U->>A: POST /bookings with an idempotency key
  A->>A: Examine the session and the input
  A->>D: INSERT the booking
  D->>D: Examine chairs, grade limit and overlap
  alt The room is free
    D-->>A: The new booking
    A-->>U: 201 Created
  else A different user has the room
    D-->>A: booking_no_overlap
    A->>D: Is there a booking with this key?
    D-->>A: No
    A-->>U: 409 ROOM_TAKEN
    U->>A: Search again for free rooms
  end
```

- The app does not examine first and write later. A different request can occur between these two steps.
- If the network fails, the browser sends the same key again. The API then returns the first booking.

### Release a room when nobody arrives

1. Each minute, `work` finds bookings that are 10 minutes past their start without a check-in.
2. It changes them to `no_show`. The room is free immediately.
3. It sends an email to the organizer.

One SQL statement does steps 1 and 2, so two copies of the worker cannot do the work two times.

### Sign in with Google

1. The browser goes to `/auth/google`. The API makes a `state`, a `nonce` and a PKCE value.
2. Google sends the user back with a code.
3. The API changes the code into a token, then examines the signature, issuer, audience and `nonce`.
4. The API accepts the user only if Google verified the email, and the email is on the allow list.
5. A new user gets the role `employee` and grade 1. An admin can change both.
6. The API makes a session and sends a secure cookie.

## 7. API

`api/openapi.yaml` is the contract. Go server types and TypeScript types come from this file.

| Method and path | Role | Function |
| --- | --- | --- |
| `POST /api/auth/password` | All | Sign in with a username and password |
| `GET /api/auth/google` | All | Start the Google sign-in |
| `POST /api/auth/sign-out` | Signed in | End the session |
| `GET /api/me` | Signed in | Own name, role and grade |
| `GET /api/towers` | Signed in | Towers with their floors |
| `GET /api/rooms/available` | Signed in | Search with time, people and filters |
| `POST /api/bookings` | Signed in | Book |
| `GET /api/bookings/mine` | Signed in | Own bookings |
| `POST /api/bookings/{id}/check-in` | Organizer | Check in |
| `POST /api/bookings/{id}/extend` | Organizer | Extend |
| `POST /api/bookings/{id}/check-out` | Organizer | Leave |
| `POST /api/bookings/{id}/cancel` | Organizer, room manager | Cancel |
| `/api/admin/rooms` | Room manager | Change rooms |
| `/api/admin/users` | Admin | Change role, grade and status |
| `/api/admin/limits` | Admin | Change the limit for each grade |
| `/api/admin/insights` | Room manager | Reports and forecast |

All errors have the same shape:

```json
{ "error": { "code": "ROOM_TAKEN", "message": "This room was booked a moment ago.", "requestId": "..." } }
```

## 8. The Python part

| Command | Function | Output |
| --- | --- | --- |
| `simulate` | Makes 6 months of realistic bookings for the dummy rooms | Rows in a test or demo database |
| `report` | Calculates room use, no-shows and wasted chairs | Tables in the `insights` schema |
| `forecast` | Predicts how busy each tower is in the next 7 days | Tables in the `insights` schema |

Rules for this part:

- It uses its own database user. This user can read one view, and can write only to the `insights` schema.
- The view has no titles, names or user IDs. The reports are about rooms, not about people.
- The forecast must be better than a simple baseline: the same hour of the week before. If it is not better, use the baseline.
- The simulated data has known patterns. The tests examine if the reports find them.
- The screens show the date of the data, and say that the demo data is simulated.

## 9. Load

The numbers are targets for the load test, not measurements.

| Value | Calculation | Result |
| --- | --- | --- |
| Average requests | 5,000 employees × 40 requests ÷ 28,800 seconds | 7 each second |
| Peak requests | Average × 10 | 70 each second |
| Requests at the same time | 70 requests × 0.3 seconds | 21 |
| Database connections | 2 API copies × 10, and 5 for the worker | 25 |

One small server can do this. For this reason, the design has no cache, no message broker and no microservices.

If the load increases, do these steps in this order:

1. Correct the slowest queries.
2. Add more copies of `serve`. It keeps no data in memory between requests.
3. Use a larger database.
4. Add a read replica for the reports.

## 10. Failures

| Failure | What occurs |
| --- | --- |
| Two people book at the same time | One booking. The other person sees free rooms |
| The browser sends a request two times | One booking, because the key is the same |
| The worker stops for one hour | Release is late. The next run releases all old bookings |
| Email fails | The queue tries again. The booking does not change |
| Google sign-in fails | Password sign-in continues to operate |
| The Python job fails | The old report stays, with its date |
| A new version has an error | Go back to the version before it. The database operates with both |

## 11. Security

| Risk | Control |
| --- | --- |
| A person uses the account of a different person | Argon2id passwords, attempt limits and short sessions |
| An employee sees or changes a booking of another person | The SQL statement includes the organizer ID |
| An employee increases their own grade | Only an admin route can change a grade, and the audit log records it |
| A stolen session | Secure, HttpOnly and SameSite cookie. The server can end all sessions |
| A request from a different website | The API refuses state changes from other origins |
| Secret values in the public repository | A scan in the pipeline, and `.env` in `.gitignore` |
| Unknown people sign in to the demo | An allow list for Google, and no public sign-up |

## 12. Operation

- **Logs:** structured JSON with `log/slog`, and one request ID from the browser to the SQL.
- **Health:** `/healthz` shows that the program operates. `/readyz` shows that the database answers.
- **Measurements:** request time, error rate, database connections, and time since the last worker run.
- **Alert:** the worker did not run for 5 minutes, or more than 1% of requests fail.
- **Deployment:** one container image for Go, one for Python and one managed PostgreSQL.
- **Backup:** each day, with a restore test before the first release.

## 13. What this design does not have

| Not used | Reason | Add it when |
| --- | --- | --- |
| Microservices | One team and a small load | Teams must release at different times |
| Redis | PostgreSQL has the sessions and the queue | The load test shows a database limit |
| Kafka | There is no large stream of events | Other systems need all booking events |
| FastAPI service | The Python work is not urgent | A user needs a result while they wait |
| Live updates | A new search each 30 seconds is sufficient | Users ask for a live floor map |
