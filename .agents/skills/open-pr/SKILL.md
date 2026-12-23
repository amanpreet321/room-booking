---
name: open-pr
description: Push the branch of one completed task and open a GitHub pull request. Use when the user types /open-pr with a task number after /check-task passes. Do not use it to merge.
---

# Open a pull request

1. Make sure that the current branch is `task/<number>-<short-name>`. If it is `main`, stop.
2. Run `git status`. If files are not committed, show them and ask.
3. Make sure that `/check-task` passed for the last commit. If not, stop and use `check-task`.
4. Examine `git diff main...HEAD` for secret values, `.env` files and files that are not in the plan.
5. Push the branch with `git push -u origin HEAD`. Never use `--force`.
6. Fill in `.github/pull_request_template.md` with the evidence. Do not mark the items under "Before the merge". A person marks them.
7. Open the pull request with `gh pr create --base main`. Use the title `T05: Room search` as a pattern.
8. Watch the pipeline with `gh pr checks --watch`.
9. Show the address of the pull request and the result of the pipeline.

If the pipeline fails, read the log and correct the cause. After two failed corrections, stop and tell the user.

Never merge, approve or close a pull request. Never change the repository settings.
