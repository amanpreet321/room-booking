# Tasks

Do the tasks in this order. Do one task in each session. `/build-task` marks the task as complete in its own pull request, so the mark arrives with the merge.

## Stage 1: Base

- [x] **T00 Repository.** Make the folders in `docs/SYSTEM-DESIGN.md` and the commands in `AGENTS.md`. Add a local PostgreSQL, `.env.example`, two health checks and JSON logs. Make sure that the pipeline passes with the new commands.
- [x] **T01 Database.** Change `db/reference/schema.sql` into migrations. Add tables for sign-in identities and the audit log. Copy the reference tests into `internal/bookings`. Tests: AT-01, AT-02, AT-07, AT-08, AT-09, AT-32.
- [ ] **T02 Password sign-in, roles and grades.** Add sessions, passwords, three roles, attempt limits and `create-admin`. Tests: AT-22, AT-23, AT-24, AT-25.
- [ ] **T03 Google sign-in.** Add Google with the allow list. Use a test provider in the pipeline. Tests: AT-21, AT-33.

## Stage 2: Booking API

- [ ] **T04 Towers, floors and rooms.** Write `api/openapi.yaml` and the API to read towers, floors, types and rooms. Tests: AT-25.
- [ ] **T05 Room search.** Add the search with time, people, tower, floor, type, displays and voice equipment. Tests: AT-01, AT-02, AT-03, AT-04, AT-05, AT-06, AT-34.
- [ ] **T06 Booking.** Add the API to make a booking, with an idempotency key and clear errors. Tests: AT-07, AT-08, AT-09, AT-10, AT-11, AT-32.
- [ ] **T07 Check-in, extension, check-out and cancellation.** Add the four API functions. Tests: AT-13, AT-15, AT-17, AT-19, AT-20.
- [ ] **T08 Worker.** Release rooms without check-in, and complete ended bookings, each minute. Tests: AT-16, AT-18.

## Stage 3: Employee screens

- [ ] **T09 App frame and sign-in screen.** Add navigation, theme, error page, Google button and password form. Tests: AT-21, AT-23.
- [ ] **T10 Find a room.** Add the time selector, tower selector, floor tabs, filters and room cards. Tests: AT-01, AT-03, AT-04, AT-05, AT-29, AT-34.
- [ ] **T11 Book a room.** Add the booking form and the "room taken" state. Show the maximum time for the grade. Tests: AT-08, AT-12, AT-32.
- [ ] **T12 My bookings.** Add check-in, extend, leave and cancel. Show only the buttons that are possible now. Tests: AT-13, AT-17, AT-19, AT-20.
- [ ] **T13 QR check-in.** Add the page that a door QR code opens. Keep the room code through the sign-in. Tests: AT-14, AT-15.

## Stage 4: Administration

- [ ] **T14 Room management.** Add screens to change rooms, equipment and status, and to print QR codes. Before a change that affects later bookings, show these bookings. Let the room manager cancel a booking with a reason. Tests: AT-06, AT-26, AT-27.
- [ ] **T15 Users, grades and audit log.** Add screens to make, disable and change users, to change the limits, and to read the audit log. Tests: AT-22, AT-24, AT-28, AT-35.
- [ ] **T16 Reminders and deletion of old data.** Send the two reminders by email from the worker. Never send the same reminder two times. Delete personal data after 12 months. Tests: write them with the plan.

## Stage 5: Insights with Python

- [ ] **T17 Simulated data.** Add the Python package, its database user, the view `insights.booking_facts` and the command `simulate`. Tests: AT-36.
- [ ] **T18 Room use report.** Add the command `report`, the API to read it and a screen for room managers. Tests: AT-37.
- [ ] **T19 Demand forecast.** Add the command `forecast` with the baseline comparison. Show the next 7 days on the screen. Tests: AT-38.

## Stage 6: Release

- [ ] **T20 Full browser test.** Test one complete path: sign in, find, book, check in, leave and find the room again. Add the browser tests to the pipeline. Tests: AT-17, AT-31.
- [ ] **T21 Security review.** Examine each route for session, role, grade and owner. Examine packages, headers and logs. Tests: AT-22, AT-25, AT-27, AT-35.
- [ ] **T22 Load test.** Write the Locust test. Make 500 rooms and 1,000,000 bookings. Test the peak load for 30 minutes. Tests: AT-07, AT-30.
- [ ] **T23 Demo release.** Make the container images, the deployment file and demo accounts for each grade. Add screenshots and the load test result to `README.md`.

After T23, a person releases version 1. First, do a restore test and a rollback test. The restore test uses a copy of the backup.

## Later
- Door screen with a QR code that changes each minute
- Synchronization with Google Calendar or Outlook
- Repeated bookings
- Sensors that release an empty room
- A live floor map
