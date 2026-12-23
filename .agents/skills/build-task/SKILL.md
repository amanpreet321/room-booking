---
name: build-task
description: Build one approved task with a test first. Use when the user types /build-task with a task number and a plan has approval. Do not use it without an approved plan.
---

# Build one task

1. Make sure that the user approved the plan for this task. If not, stop and use `plan-task`.
2. Make a Git branch with the name `task/<number>-<short-name>`.
3. Write the tests from the plan. Run them. Show that they fail for the correct reason.
4. Make the smallest change that passes the tests.
5. Run the tests of this module after each step.
6. Run `make check` and `make test`.
7. Mark the task as complete in `docs/TASKS.md`.
8. Commit with the task number in the message. Do not push. The `open-pr` skill does this.

## Stop and ask the user if
- The specification and the code do not agree.
- You must change a file that is not in the plan.
- You need a new package or a change to `db/reference`.
- An approved test fails, and you think that the test is wrong.
- The same check fails after two corrections.

## At the end
Show the changed files, the number of changed lines, and the items that you did not examine.
