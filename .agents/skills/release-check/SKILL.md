---
name: release-check
description: Examine if the main branch is ready for a release and write a report. Use when the user types /release-check. Do not use it to deploy.
---

# Examine a release

Do not deploy. Do not use a production system. A person makes the release.

1. Run `make check`, `make test` and `make test-browser` on the main branch.
2. Make sure that each acceptance test in `docs/SPEC.md` has a test or a written manual check.
3. Read the new migrations. Make sure that the version before this release can use the new database.
4. Examine the packages for known security problems with `govulncheck ./...`, `uv audit` and `bun audit`.
5. Search the repository for secret values.
6. Find the last load test result. Compare it with the limits in `docs/SPEC.md`.
7. Find the date of the last restore test and the last rollback test.
8. Write a report with three lists: **Ready**, **Must correct before the release** and **Not examined**.

If a result has no evidence, put it in **Not examined**.
