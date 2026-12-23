---
trigger: glob
description: Rules for Go code in the API and the worker
globs: "**/*.go, go.mod"
---

# Go rules

- Use the standard library first: `net/http`, `log/slog`, `errors` and `testing`.
- Give each function that uses the network or the database a `context.Context` as its first parameter.
- Return errors. Add context with `fmt.Errorf("...: %w", err)`. Do not use `panic` in a request.
- Keep HTTP code in `http.go`, rules in `service.go` and SQL in `db/queries`.
- Give each server, client and query a time limit.
- Do not start a goroutine unless something waits for it or stops it.
- Do not keep user data in global variables.
- Make table tests. Run them with `-race`.
- Do not change generated files. Change the SQL or `api/openapi.yaml`, then run `make generate`.
