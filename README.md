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

Rules:

- `/` matches only `/`. It is not a catch-all. Use `/{path...}` to match every path.
- By default, a trailing `/` in a registered path is dropped, except for `/` itself. `Get("/users/")` serves `/users`, and `GET /users/` returns 404. It matches exactly only with `app.StrictSlash(true)`.
- If the path exists but not for that method, Fuse returns `405 Method Not Allowed` with an `Allow` header.
- With `app.StrictSlash(true)`, `/a` and `/a/` are different paths. The other form returns 404. Untidy paths such as `//a` are still redirected to the clean path.
- Set up routes, middleware, `OnError` and `NotFound` before you start serving. These calls are not safe while the app is serving.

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

Global middleware runs for every request, including 404 and 405 responses. It does not matter whether you call `Use` before or after you register routes.

Global middleware can read `c.Param` only after it calls `next`. Before that, the route is not matched yet, so `c.Param` returns `""` and `Request.Pattern` is empty. Put access checks that use params in group middleware.

The outer `func(next)` of a middleware runs at setup, not on every request. Variables declared there are shared by all requests, so keep per-request state inside the returned handler.

Middleware that wraps `c.Writer` or writes after `next`, such as compression, must not commit the response when `next` returns an error. Otherwise a 405 or a handler error becomes an empty 200. It should also restore `c.Writer` before it returns.

### CORS

Install `CORS` with `app.Use`. Preflight requests are then answered with 204, even for unknown paths.

`AllowCredentials: true` needs explicit origins. `CORS` panics at setup if the origins are `*` or empty.

```go
app.Use(fuse.CORS(fuse.CORSOptions{
	AllowOrigins:     []string{"https://app.example.com"},
	AllowCredentials: true,
}))
```

On a group, middleware runs only when a route matches, so the group needs `OPTIONS` routes, including one for its own root:

```go
api := app.Group("/api", fuse.CORS(fuse.CORSOptions{
	AllowOrigins: []string{"https://app.example.com"},
}))
preflight := func(c *fuse.Context) error {
	c.Status(http.StatusNoContent)
	return nil
}
api.On("OPTIONS", "/", preflight)
api.On("OPTIONS", "/{path...}", preflight)
```

Without the `/` route, a preflight to `/api` gets a redirect, which browsers reject.

These routes make unknown paths in that group return 405 for other methods.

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

- Errors with a `StatusCode()` map to that status. This covers `*fuse.HTTPError`.
- Only request-binding errors (`BindJSON`, `BindForm`, `ParseMultipartForm`, `FormFile`) become `400` automatically. A bad JSON body gives 400. A wrong content type gives 415.
- A body over the limit gives `413`.
- A network failure while reading the body gives a generic `500`.
- A wrong method gives `405` and goes to `OnError`.
- Any other error returns `500` (JSON fallback when `Accept: application/json` is requested). If you decode JSON yourself and return the raw error, it is a 500. Use `BindJSON` or return an `HTTPError`.
- A recovered panic is logged with its stack trace. The response never includes the panic value.

Custom handlers:

```go
app.OnError(func(c *fuse.Context, err error) {
	code, message := http.StatusInternalServerError, "internal error"

	var statusErr interface {
		error
		StatusCode() int
	}
	if errors.As(err, &statusErr) {
		code, message = statusErr.StatusCode(), statusErr.Error()
	}

	_ = c.JSON(code, map[string]string{"error": message})
})

app.NotFound(func(c *fuse.Context) error {
	return c.Text(http.StatusNotFound, "custom not found")
})
```

The `OnError` example covers `*fuse.HTTPError` and binding errors. If you always send 500 from `OnError`, wrong-method requests become 500s.

An oversized body arrives as `*http.MaxBytesError`. Handle it separately and send 413.

Binding errors keep their cause. Use `errors.Is` and `errors.As` on them, not `==` or type assertions.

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
- Before `1.0.0`, a `MINOR` release may also include breaking changes; the changelog lists them
- Targets latest stable Go line (currently Go 1.26.x)
