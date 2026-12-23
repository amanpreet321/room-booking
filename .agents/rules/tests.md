---
trigger: glob
description: Rules for unit, database and browser tests
globs: "**/*_test.go, **/*.test.ts, **/*.test.tsx, tests/**, insights/tests/**"
---

# Test rules

- Put the acceptance test number in the test, for example `t.Run("AT-07 only one booking", ...)`.
- Write the test first. Show that it fails for the correct reason.
- Test bookings with a real PostgreSQL database. Do not use a mock for the database.
- Do not wait for real time. Move the times of the test data.
- Use one fixed time in each test, so that two equal times are exactly equal.
- Test the refusal also: no session, incorrect role and different owner.
- Do not make a test weaker, skip it or remove it. Stop and ask.
