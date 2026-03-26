# Changelog

All notable changes to Fuse are documented in this file.

The format follows Keep a Changelog principles and this project uses Semantic Versioning.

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
