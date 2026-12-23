---
trigger: glob
description: Rules for the Python insights jobs and load tests
globs: "insights/**, tests/load/**"
---

# Python rules

- Use `uv` for packages, `ruff` for style and `pytest` for tests. Add types to all functions.
- Use Polars for tables. Keep SQL simple, and read only the view `insights.booking_facts`.
- Write only to the `insights` schema. Never change a booking, a room or a user.
- Never read or keep titles, names, emails or user IDs.
- Make each job safe to run two times. Replace the results in one transaction.
- Use a fixed seed for random data, so that a test gives the same result each time.
- Compare each forecast with the simple baseline. If it is not better, save the baseline.
- `simulate` must stop if the setting `ALLOW_SIMULATED_DATA` is not `yes`.
