package main

import (
	"log"
	"net/http"
	"time"

	fuse "github.com/SVGamage/Fuse"
)

func main() {
	app := fuse.New()

	app.Get("/", func(c *fuse.Context) error {
		return c.Text(http.StatusOK, "hello from Fuse")
	})

	log.Println("basic example listening on :8080")
	if err := fuse.ServeGraceful(":8080", app, 10*time.Second); err != nil {
		log.Fatal(err)
	}
}
