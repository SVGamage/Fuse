package fuse_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	fuse "github.com/SVGamage/Fuse"
)

func Example() {
	app := fuse.New()

	app.Get("/hello/{name}", func(c *fuse.Context) error {
		return c.Text(http.StatusOK, "Hello "+c.Param("name"))
	})

	res := app.TestPath(http.MethodGet, "/hello/Fuse", nil)
	fmt.Println(res.Code, res.Body)
	// Output: 200 Hello Fuse
}

// Access checks that use path parameters belong in group middleware, which runs
// after routing.
func Example_groupMiddleware() {
	requireOwner := func(next fuse.HandlerFunc) fuse.HandlerFunc {
		return func(c *fuse.Context) error {
			if c.Header("X-User") != c.Param("user") {
				return fuse.NewHTTPError(http.StatusForbidden, "not your account")
			}
			return next(c)
		}
	}

	app := fuse.New()
	accounts := app.Group("/accounts/{user}", requireOwner)
	accounts.Get("/", func(c *fuse.Context) error {
		return c.Text(http.StatusOK, "welcome "+c.Param("user"))
	})

	for _, user := range []string{"ada", "bob"} {
		req, _ := http.NewRequest(http.MethodGet, "/accounts/ada", nil)
		req.Header.Set("X-User", user)
		res := app.Test(req)
		fmt.Println(res.Code, res.Body)
	}
	// Output:
	// 200 welcome ada
	// 403 not your account
}

func Example_bindJSON() {
	app := fuse.New()
	app.Post("/users", func(c *fuse.Context) error {
		var input struct {
			Name string `json:"name"`
		}
		if err := c.BindJSON(&input); err != nil {
			return err
		}
		return c.JSON(http.StatusCreated, input)
	})

	for _, body := range []string{`{"name":"Ada"}`, `{"name":1}`} {
		req, _ := http.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		fmt.Println(app.Test(req).Code)
	}
	// Output:
	// 201
	// 400
}

func Example_errorHandler() {
	app := fuse.New()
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
	app.Get("/report", func(c *fuse.Context) error {
		return errors.New("database password rejected")
	})

	fmt.Println(app.TestPath(http.MethodGet, "/report", nil).Body)
	fmt.Println(app.TestPath(http.MethodPost, "/report", nil).Body)
	// Output:
	// {"error":"internal error"}
	// {"error":"Method Not Allowed"}
}
