# Workflow: build a room booking platform in Antigravity

This kit applies the manual to one product. You put it in an empty repository, and Antigravity builds the app one small task at a time.

## The workflow

```mermaid
flowchart LR
  A["/plan-task"] --> B{You approve the plan?}
  B -- No --> A
  B -- Yes --> C["/build-task"]
  C --> D["/check-task"]
  D --> P["/open-pr"]
  P --> E["/review-change in a new session"]
  E --> F{You approve the change?}
  F -- No --> C
  F -- Yes --> G[Merge, then start the next task]
```

Do this cycle for each task in [TASKS.md](docs/TASKS.md). You make two decisions in each cycle: the plan and the merge.

## What is in the kit

| File | Purpose |
| --- | --- |
| [AGENTS.md](AGENTS.md) | Short instructions that the agent always reads |
| `.agents/rules/` | Rules for Go, Python, the database, security, the screens and the tests |
| `.agents/skills/` | The six commands of the workflow |
| [docs/GITHUB.md](docs/GITHUB.md) | How to put the project on GitHub and protect it |
| `.github/` | The pipeline and the pull request form |
| [docs/SYSTEM-DESIGN.md](docs/SYSTEM-DESIGN.md) | Parts, data, flows, failures and security |
| [docs/SPEC.md](docs/SPEC.md) | What to build, with 38 acceptance tests |
| [docs/TASKS.md](docs/TASKS.md) | 24 small tasks in the correct order |
| [docs/DECISIONS.md](docs/DECISIONS.md) | Technical decisions and their reasons |
| `db/reference/` | Database design and Go code for bookings, with 19 tests |

The commands are **skills**. Antigravity deprecated its older workflow files, so this kit does not use them.

## Step 1: Prepare (do this one time)

1. Make a new folder for the project.
2. Copy all the files of this kit into it. Include the hidden items `.agents`, `.github` and `.gitignore`.
3. Read `docs/SYSTEM-DESIGN.md` and `docs/SPEC.md`. Change the values that you do not agree with.
4. Install Go 1.27, uv, Bun and Docker.
5. Put the project on GitHub. Do the steps in [GITHUB.md](docs/GITHUB.md).
6. Open the repository folder in Antigravity.
7. Type `/` in the chat. Make sure that you see `plan-task`, `build-task`, `check-task`, `open-pr`, `review-change` and `release-check`.

### Settings in Antigravity

The names can be different in your version.

| Setting | Value | Reason |
| --- | --- | --- |
| Plan or artifact review | Request review | The agent waits for your approval |
| Terminal commands | Request review | You see each new command first |
| Allowed commands | `go test`, `uv run pytest`, `make check`, `make test`, `git status`, `git diff` | Safe commands do not stop the work |
| Denied commands | `git push --force`, `gh pr merge`, `gh repo delete`, `goose down`, deployment commands | The agent must not do these operations |
| Mode | Planning for tasks, Fast for very small corrections | A plan prevents large errors |

Do not give the agent production passwords or production access. Protect the main branch on GitHub, and make the pipeline mandatory. A written rule can fail, but a permission does not depend on the agent.

## Step 2: Do one task

This example uses task T05, the room search.

**1. Plan.** Start a new session. Select Planning mode, then type:

```text
/plan-task T05
```

Read the plan. Make sure that it names the files, the acceptance tests and the risks. Write comments on the plan if something is wrong. Then approve it.

**2. Build.** In the same session, type:

```text
/build-task T05
```

The agent writes a test that fails, then writes the code that passes it.

**3. Check.** In the same session, type:

```text
/check-task T05
```

Read the command output. For a screen, look at the screenshots.

**4. Open a pull request.** In the same session, type:

```text
/open-pr T05
```

The agent pushes the task branch and opens a pull request. The pipeline starts automatically.

**5. Review.** Start a **new** session. If possible, select a different model. Then type:

```text
/review-change T05
```

A new session does not have the assumptions of the first session. Give critical and important problems to the first session, and ask for corrections.

**6. Merge.** Read the change yourself on GitHub. Merge it when the pipeline passes. The agent never merges.

Before the next task, run `git switch main` and `git pull`.

## Step 3: Look closely at these tasks

An error in these tasks causes the most damage. Read each line of the change.

| Task | What you examine |
| --- | --- |
| T01 Database | The overlap rule is in the migration, and all 19 tests pass |
| T02 and T03 Sign-in | No public sign-up, the allow list operates, and no user can change their own grade |
| T06 Booking | 20 requests at the same time make one booking |
| T07 and T08 Check-in and release | A room becomes free at the correct time |
| T17 to T19 Python | The jobs cannot read names, and the forecast is compared with the baseline |
| T22 Load test and the release | The measured numbers, the restore test and the rollback test |

## Step 4: Release

1. Type `/release-check` in a new session.
2. Read the report. A person makes the release, not the agent.
3. Release the public demo with dummy data.
4. Add the load test result and screenshots to `README.md`.

## If the agent fails

| What you see | What to do |
| --- | --- |
| The same error after two corrections | Stop. Start a new session with a smaller task |
| The new session also fails | A person examines the cause |
| The agent changes an approved test | Reject the change. Ask why the test failed |
| The change has more than 300 lines | Ask the agent to divide the task |
| The agent does not obey a rule | Make sure that the rule file has a correct `trigger` line |
| The specification and the code do not agree | Correct the specification first, then the code |

If the agent makes the same error in three tasks, add one line to the applicable rule file. If a line does not prevent an error, remove it.

## Can more than one agent work at the same time?

Yes, but only after T09. Before that, each task needs the task before it.

After T09, two agents can work at the same time. One does T10 to T13, and one does T14 to T19. Give each agent its own Git worktree. Do not let two agents change the same files.

## How a booking changes

```mermaid
stateDiagram-v2
  [*] --> booked: Employee books
  booked --> checked_in: Employee checks in
  booked --> cancelled: Employee cancels
  booked --> no_show: No check-in in 10 minutes
  checked_in --> completed: Employee checks out early
  checked_in --> completed: The time ends
  cancelled --> [*]
  no_show --> [*]
  completed --> [*]
```

A room is hidden only while a booking is `booked` or `checked_in`, and only for the time that overlaps. All other states make the room free immediately.
