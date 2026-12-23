---
name: check-task
description: Collect evidence that one task works. Use when the user types /check-task with a task number after a build. Do not use it to add functions.
---

# Check one task

1. Run `make check` and `make test`. If the task has a screen, also run `make test-browser`.
2. Compare the change with each acceptance test of the task.
3. If the task has a screen, open it in the browser at 390 and 1440 pixels wide. Save a screenshot of each.
4. For a screen, also examine the loading, empty and error states, and use only the keyboard.
5. For an API, send a request without a session, with an incorrect role and with a different owner.
6. Show this report:

| Acceptance test | Evidence | Result |
| --- | --- | --- |
| AT-00 | Command, test name or screenshot | Pass, fail or not examined |

7. Add the full output of each command that failed.
8. List each item that you did not examine. Never write "pass" without evidence.

Correct an error only if it is in this task. After two failed corrections, stop and tell the user.
