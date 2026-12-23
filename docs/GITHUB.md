# Put the project on GitHub

Do this one time, before task T00. You need a GitHub account, Git and the GitHub command line tool (`gh`).

## 1. Sign in

```bash
gh auth login
```

Follow the steps in the browser. Do not give a token to the agent in the chat.

## 2. Make the repository

Open a terminal in the folder that has `WORKFLOW.md`. Then run:

```bash
git init -b main
git add .
git status
```

Read the list. Make sure that it includes `.agents` and `.github`, and that it does not include `.env`. **This repository is public, so all people can read it.** Then run:

```bash
git commit -m "Add the project kit"
gh repo create room-booking --public --source=. --push
```

You can also use **Source Control > Publish to GitHub** in Antigravity, and select the public repository.

## 3. Look at the pipeline

```bash
gh run watch
```

The first run searches for secret values and runs the 19 database tests. Wait until it passes.

## 4. Protect the main branch

On GitHub, open **Settings > Rules > Rulesets**, and make a branch ruleset for `main`:

| Rule | Value |
| --- | --- |
| Enforcement | Active |
| Bypass list | Empty |
| Require a pull request before merging | On |
| Required approvals | 1 for a team, 0 if you work alone |
| Require status checks to pass | On, and select `check` |
| Block force pushes | On |
| Restrict deletions | On |

GitHub does not let you approve your own pull request. For this reason, use 0 if you work alone.

Rulesets are free for a public repository. Also open **Settings > Advanced Security**, and turn on secret scanning with push protection.

## 5. Use GitHub for each task

```mermaid
flowchart LR
  A[Task branch] --> B["/open-pr"]
  B --> C[Pipeline]
  C --> D["/review-change"]
  D --> E[A person merges]
  E --> F[Update main]
```

After a merge, run these commands before the next task:

```bash
git switch main
git pull
```

## If something fails

| What you see | What to do |
| --- | --- |
| A secret value is in a commit | Replace the secret immediately. It is not safe to only delete the file |
| The `check` item is not in the list | Wait for the first pipeline run, then look again |
| `gh` says that the repository exists | Use a different name, or connect the existing repository with `git remote add origin <address>` |
