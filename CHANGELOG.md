# Changelog

All notable changes to Fuse are documented in this file.

The format follows Keep a Changelog principles and this project uses Semantic Versioning.

## [0.3.0] - 2026-12-28

The library API and its behavior are the same as in 0.2.0. The breaking change is the removed command.

### Added

- Doc comments for the whole public API, and runnable examples, for pkg.go.dev.

### Removed

- **The `fuse` command (`cmd/fuse`).** Use `go run`, `go build` and `go test` directly. `fuse run basic` is now `go run ./examples/basic`. If you installed it, delete the `fuse` binary from your Go `bin` directory.

## [0.2.0] - 2026-12-21

### Changed

- **Global middleware runs before routing.** `c.Param` returns `""` and `Request.Pattern` is empty until `next` returns. Access checks based on params silently stop working there. Move them to group middleware, or check after `next` only when that is safe, because the handler has already run by then.
- **The outer `func(next)` of a middleware now runs at setup, not on every request.** For global middleware it runs again on later `Use` calls. Variables declared there are shared by all requests, so per-request state belongs inside the returned handler.
- `/` no longer acts as a catch-all. Use `/{path...}` for that.
- Wrong-method requests return 405 and go to `OnError`, not `NotFound`. An `OnError` that always sends 500 turns them into 500s. Use the error's `StatusCode()`, as in the README example.
- Global middleware now runs on 404s and 405s, so global auth may answer 401 for unknown paths.
- `CORS` with credentials now needs explicit origins, or the app panics at startup.
- Handlers that decode JSON themselves and return the raw error now give 500. Use `BindJSON`, or return an `HTTPError`.
- Type assertions directly on a binding error, such as `err.(*json.SyntaxError)`, must become `errors.As`. Direct comparisons, such as `err == http.ErrMissingFile`, must become `errors.Is`.
- Strict mode can panic at startup for route pairs that used to register, such as `/{a}/` with `/x/{path...}`.
- Untidy unknown paths such as `//nope` redirect to the clean path before the 404.
- `c.Writer` no longer implements `http.Pusher` directly.
- `CORS` always sends `Vary: Origin` when explicit origins are configured.
- `BindJSON` returns 400 instead of 500 when a custom type fails to decode, such as a bad `time.Time`.
- Network failures while binding stay a generic 500.

### Fixed

- `Get("/")` matched every GET path. `/` now matches only `/`.
- CORS preflight to a `Get` route returned 404. Global `CORS` now answers it with 204.
- Global middleware skipped unmatched requests. It now runs for every request, 404 and 405 included.
- `Use()` after a route silently skipped that route. Global middleware now applies regardless of registration order.
- A wrong method returned 404. It now returns 405 with an `Allow` header.
- Direct writes to `c.Writer` were not tracked. They are now, so an error page is never appended to a started response.
- Any wrapped `io.EOF` or JSON error became a 400 and exposed its message. Only request-binding errors do now.
- `CORS` accepted a wildcard origin with credentials. `CORS()` now panics at setup with a clear message.
- `BindJSON` panicked on a nil body. It now returns a 400 error.
- `Recover` discarded the panic. It now logs the panic value and stack.

### Notes

- With `StrictSlash(true)`, `/a` and `/a/` are different paths for every method. The other form returns 404. Untidy paths such as `//a` are still redirected.
- Routes, `Use`, `OnError` and `NotFound` are setup-only calls and are not safe while serving.
- Version bumped to `v0.2.0`.

## [0.1.2] - 2026-03-26

### Added

- Added standard MIT `LICENSE` file to make the module natively compliant with the pkg.go.dev license policy.

### Notes

- Version bumped to `v0.1.2`.

## [0.1.1] - 2026-03-19

### Added

- Graceful server lifecycle helpers:
  - `ServeGracefulContext(...)`
  - `ServeGracefulWithConfig(...)`
  - `DefaultGracefulConfig()`
- `GracefulConfig` options for shutdown timeout, read-header timeout, and OS signals.
- Graceful shutdown tests covering invalid startup, context cancellation, and config defaults.

### Changed

- Examples now use graceful server startup/shutdown via `fuse.ServeGraceful(...)`.
- Quick-start docs updated with graceful startup guidance and advanced config snippet.
- Shutdown path now logs lifecycle events (`signal received`, `draining`, `complete`/`failed`).
- Logger duration output now uses `time.Duration` string formatting for precise small-duration visibility.

### Notes

- Version bumped to `v0.1.1`.

## [0.1.0] - 2026-03-18

### Added

- Initial public release of Fuse as a stdlib-only, Hono-inspired Go framework.
- Core app/router API: `New`, `Get`, `Post`, `Put`, `Patch`, `Delete`, `All`, `On`, `ServeHTTP`.
- Grouping and prefix composition: `Group(...)` with nested group support.
- Global and grouped middleware pipeline with deterministic execution order.
- Error handling hooks and defaults: `OnError(...)`, `NotFound(...)`, `Recover()`.
- Context helpers for request/response ergonomics:
  - Request: `Param`, `Query`, `Header`, `BindJSON`, `BindForm`, `ParseMultipartForm`, `FormFile`, `LimitBody`.
  - Response: `SetHeader`, `Status`, `Text`, `JSON`, `HTML`, `Redirect`.
- Built-in middleware pack:
  - `Logger()`
  - `RequestID()`
  - `CORS(CORSOptions)`
  - `BodyLimit(...)`
  - `Timeout(...)`
- Testing utilities: `App.Test(req)` and `App.TestPath(method, path, body)`.
- Runnable examples:
  - `examples/basic`
  - `examples/groups`
  - `examples/middleware`
- Benchmarks for routing and middleware overhead.
- CLI utility under `cmd/fuse` with:
  - `fuse run`
  - `fuse build`
  - `fuse test`
- Repository structure split into `core/`, `tests/`, and root public facade (`fuse.go`).

### Notes

- Tag created and pushed as `v0.1.0`.
