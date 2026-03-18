# Fuse

Fuse is a small Hono-like HTTP framework for Go, built with standard library packages only.

## Scope

- Ergonomic routing with method-based handlers.
- Middleware pipeline (global + group-level composition).
- Context helpers for params, query, headers, text/json/html/redirect responses.
- Request binding helpers and body-size limiting.
- Built-in middleware: recover, logger, request-id, cors, body-limit, timeout.

## Non-goals

- External dependency integration in core framework.
- ORM, template engine, validation framework, or DI container.
- Multi-version compatibility guarantees for old Go releases.

## Quick Start

```go
package main

import (
	"log"
	"net/http"

	"github.com/SVGamage/Fuse"
)

func main() {
	app := fuse.New()
	app.Get("/", func(c *fuse.Context) error {
		return c.Text(http.StatusOK, "hello")
	})

	log.Fatal(http.ListenAndServe(":8080", app))
}
```

## API Snippets

### Grouped routes

```go
api := app.Group("/api")
v1 := api.Group("/v1")

v1.Get("/users/{id}", func(c *fuse.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"id": c.Param("id")})
})
```

### Middleware

```go
app.Use(
	fuse.Recover(),
	fuse.RequestID(),
	fuse.CORS(fuse.CORSOptions{AllowOrigins: []string{"*"}}),
)
```

### Request binding

```go
type createUserRequest struct {
	Name string `json:"name"`
}

app.Post("/users", func(c *fuse.Context) error {
	var in createUserRequest
	if err := c.BindJSON(&in); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, in)
})
```

## Examples

- [examples/basic/main.go](examples/basic/main.go)
- [examples/groups/main.go](examples/groups/main.go)
- [examples/middleware/main.go](examples/middleware/main.go)

## Versioning Policy

- Fuse follows semantic versioning (`MAJOR.MINOR.PATCH`).
- `PATCH` releases are for backward-compatible bug fixes.
- `MINOR` releases may add backward-compatible APIs and behavior.
- `MAJOR` releases may remove or change public APIs.
- The project targets latest stable Go only (currently Go 1.26.x).
