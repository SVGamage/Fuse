# Fuse

Fast, minimal, Hono-inspired HTTP framework for Go using only the standard library.

Fuse is built for a straightforward developer experience: tiny API surface, explicit middleware flow, and practical defaults.

## Features

- Standard library only (`net/http`, no external runtime deps)
- Method-based routing (`Get`, `Post`, `Put`, `Patch`, `Delete`, `All`, `On`)
- Group routing with prefix composition (`Group("/api").Group("/v1")`)
- Middleware pipeline (global + group middleware)
- Context helpers for params, query, headers, and response writing
- Input helpers (`BindJSON`, `BindForm`, multipart helpers, body limit)
- Built-in middleware: `Recover`, `Logger`, `RequestID`, `CORS`, `BodyLimit`, `Timeout`
- Testing helpers (`App.Test`, `App.TestPath`)

## Install

```bash
go get github.com/SVGamage/Fuse
```

## Fuse CLI (Optional)

If you want commands like `fuse run`, `fuse build`, and `fuse test`, install the local CLI from this repo:

```bash
go install ./cmd/fuse
```

Then use:

```bash
fuse run
fuse build
fuse test
```

Useful examples:

```bash
fuse run basic
fuse run groups
fuse run middleware
fuse build middleware
fuse test -v -count=1 ./tests
```

## Quick Start

```go
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/SVGamage/Fuse"
)

func main() {
	app := fuse.New()

	app.Get("/", func(c *fuse.Context) error {
		return c.Text(http.StatusOK, "Hello Fuse")
	})

	log.Println("listening on :8080")
	log.Fatal(fuse.ServeGraceful(":8080", app, 10*time.Second))
}
```

    Advanced graceful config:

    ```go
    cfg := fuse.DefaultGracefulConfig()
    cfg.ShutdownTimeout = 15 * time.Second
    cfg.ReadHeaderTimeout = 3 * time.Second

    log.Fatal(fuse.ServeGracefulWithConfig(":8080", app, cfg))
    ```

## Routing

```go
app.Get("/users/{id}", func(c *fuse.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"id": c.Param("id"),
	})
})

app.Post("/users", createUserHandler)
app.Put("/users/{id}", updateUserHandler)
app.Delete("/users/{id}", deleteUserHandler)

app.On("HEAD", "/users", headUsers)
app.All("/ping", pingHandler)
```

## Groups

```go
api := app.Group("/api")
v1 := api.Group("/v1")

v1.Get("/users/{id}", func(c *fuse.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"id": c.Param("id")})
})
```

## Context API

### Request-side helpers

- `Param(name)`
- `Query(name)`
- `Header(name)`
- `BindJSON(dst)`
- `BindForm()`
- `ParseMultipartForm(maxMemory)`
- `FormFile(key)`
- `LimitBody(maxBytes)`

### Response-side helpers

- `SetHeader(name, value)`
- `Status(code)`
- `Text(code, body)`
- `JSON(code, value)`
- `HTML(code, html)`
- `Redirect(code, location)`

## Middleware

### Use middleware

```go
app.Use(
	fuse.Recover(),
	fuse.Logger(),
	fuse.RequestID(),
	fuse.CORS(fuse.CORSOptions{
		AllowOrigins: []string{"*"},
	}),
	fuse.Timeout(2*time.Second),
)
```

### Group middleware

```go
api := app.Group("/api", authMiddleware)
```

Built-ins:

- `Recover()`
- `Logger()`
- `RequestID()`
- `CORS(opts)`
- `BodyLimit(maxBytes)`
- `Timeout(duration)`

## Error Handling

Default behavior:

- Known HTTP-style errors map to their status code.
- Unknown errors return `500` (JSON fallback when `Accept: application/json` is requested).

Custom handlers:

```go
app.OnError(func(c *fuse.Context, err error) {
	_ = c.JSON(http.StatusInternalServerError, map[string]string{
		"error": "custom error",
	})
})

app.NotFound(func(c *fuse.Context) error {
	return c.Text(http.StatusNotFound, "custom not found")
})
```

## Testing

```go
req, _ := http.NewRequest(http.MethodGet, "/health", nil)
rec := app.Test(req)

// Optional shortcut:
rec2 := app.TestPath(http.MethodGet, "/health", nil)
```

Run tests:

```bash
go test ./...
go test -race ./...
```

Run benchmarks:

```bash
go test ./tests -run ^$ -bench Benchmark -benchmem
```

## Examples

- [examples/basic/main.go](examples/basic/main.go)
- [examples/groups/main.go](examples/groups/main.go)
- [examples/middleware/main.go](examples/middleware/main.go)

## Project Structure

```text
core/       # implementation package
tests/      # package-level and end-to-end tests
examples/   # runnable sample apps
fuse.go     # public API facade for github.com/SVGamage/Fuse
```

## Scope and Non-goals

Scope:

- Keep the API small and explicit
- Stay stdlib-only
- Focus on backend HTTP ergonomics

Non-goals:

- Full-stack framework features (ORM, DI container, template engine)
- External validator/runtime dependencies in the core package

## Versioning Policy

- Fuse follows semantic versioning (`MAJOR.MINOR.PATCH`)
- `PATCH`: backward-compatible fixes
- `MINOR`: backward-compatible additions
- `MAJOR`: breaking API changes
- Targets latest stable Go line (currently Go 1.26.x)
