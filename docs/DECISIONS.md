# Decisions

Status of all decisions: proposed. A person accepts them before T00.

## 1. The database prevents double bookings
- **Problem:** Two employees can press "Book" at the same moment.
- **Decision:** A PostgreSQL exclusion constraint refuses an overlap for the same room.
- **Reason:** A check in the app code can fail between the check and the write.
- **Worse:** The app needs PostgreSQL.

## 2. Capacity comes from the chairs
- **Decision:** The database calculates `capacity` from `chair_count`.
- **Reason:** The two numbers can never disagree.
- **Examine again if:** A room has a fire limit that is less than the number of chairs.

## 3. One Go program and one database
- **Decision:** A modular monolith with two commands: `serve` and `work`.
- **Reason:** The peak target is approximately 70 requests each second. One small system can do this.
- **Examine again if:** The load test in T22 fails after you correct the queries.

## 4. Go for the booking path, Python for the data work
- **Options:** All in Go, all in Python, or both.
- **Decision:** Both, with the database between them. The API never calls Python.
- **Reason:** Each language does the work that it does well. A Python failure cannot stop a booking.
- **Worse:** Two sets of tools, and two container images.
- **Examine again if:** The reports and the forecast give no value. Then remove Python.

## 5. A grade sets the booking time
- **Problem:** Some senior people need a room for many days, but they are not managers.
- **Decision:** Each user has a number from 1 to 99. The table `booking_limits` gives the maximum time for each room type and grade.
- **Reason:** An admin can change the limits without new code. A job title does not matter.
- **Worse:** A user can have an incorrect grade. An admin must correct it, and the audit log records it.

## 6. Google and password sign-in
- **Decision:** Google with OpenID Connect, and a username with a password. There is an allow list, and no public sign-up.
- **Reason:** This is a public portfolio project. Unknown people must not get an account automatically.
- **Examine again if:** A company uses the app. Then add its own provider with the same OpenID Connect code.

## 7. A room is hidden only for the overlap
- **Decision:** The search does not show a room that is booked for the selected time.
- **Reason:** A room with a booking at 10:00 is still useful at 14:00.

## 8. PostgreSQL also has the sessions and the job queue
- **Decision:** No Redis and no message broker.
- **Reason:** A booking and its email job are in one transaction, so they cannot disagree.
- **Examine again if:** The load test shows that the queue slows the bookings.

## 9. Migrations only go forward
- **Decision:** There are no "down" migrations. To go back, deploy the version of the app before this one.
- **Reason:** A "down" migration can delete data, and people rarely test it.
- **Worse:** Each migration must operate with the old version and the new version of the app.

## 10. Packages
The versions are from 23 December 2026. Fix the exact versions in the lock files. UUIDs come from the Go standard library.

| Function | Package | Version |
| --- | --- | --- |
| **Go** | Go with `net/http` and `log/slog` | 1.27 |
| PostgreSQL driver | jackc/pgx | 5.13.0 |
| Go code from SQL | sqlc | 1.31.1 |
| Migrations | goose | 3.30.2 |
| Job queue | riverqueue/river | 0.51.3 |
| Google sign-in | coreos/go-oidc, golang.org/x/oauth2 | 3.22.0, 0.38.0 |
| Password hash | golang.org/x/crypto (`argon2`) | 0.62.0 |
| Sessions | alexedwards/scs with its pgx store | 2.9.0 |
| Go code from OpenAPI | oapi-codegen | 2.9.0 |
| Go checks | golangci-lint, govulncheck | 2.16.0 for golangci-lint |
| **Python** | Python with uv | 3.13, 0.14.0 |
| Tables | polars | 2.2.0 |
| PostgreSQL driver | psycopg | 3.3.11 |
| Forecast | scikit-learn | 1.10.0 |
| Load test | locust | 2.48.0 |
| Checks | ruff, mypy, pytest | 0.17.8, current, 9.2.0 |
| **Screens** | react with vite | 19.3.1, 8.4.5 |
| Server data | @tanstack/react-query | 5.108.9 |
| Components | daisyui with tailwindcss | 5.8.3, 4.3.5 |
| Types from OpenAPI | openapi-typescript, openapi-fetch | 7.13.0, 0.17.0 |
| Types and style | typescript, biome | 7.1.2, 2.6.12 |
| Package tool | Bun | 1.5 |
| Browser tests | @playwright/test | 1.66.1 |
