---
name: review-change
description: Review the change of one task and report problems without changing files. Use in a new session when the user types /review-change with a task number.
---

# Review one change

Do not change files. If the task has a pull request, read it with `gh pr diff`. If not, use `git diff main...HEAD`, the task and `docs/SPEC.md`. Do not trust the description of the author.

Find problems in these areas:
1. Requirements that are missing or incorrect.
2. Two bookings for the same room and time, or a room that stays hidden after it is free.
3. Permissions: missing session check, incorrect role or grade, or a booking of a different person.
4. Times: UTC, the tower time zone, the exact start and the exact end.
5. Two requests at the same time, and the same request two times.
6. Queries that become slow with 500 rooms and 1,000,000 bookings.
7. Personal data or secret values in logs, errors or responses.
8. Tests that are missing, weaker or removed.
9. Changes that are not related to the task.

For each problem, give:
- The file and line.
- An example that causes the failure.
- The effect: critical, important or small.
- The smallest correction.

Do not report style preferences. If you find no problem, say what you examined and what you did not examine.
