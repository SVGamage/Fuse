package main

import (
	"log"
	"net/http"

	fuse "github.com/SVGamage/Fuse"
)

func main() {
	app := fuse.New()

	app.Get("/", func(c *fuse.Context) error {
		return c.Text(http.StatusOK, "hello from Fuse")
	})

	log.Println("basic example listening on :8080")
	if err := http.ListenAndServe(":8080", app); err != nil {
		log.Fatal(err)
	}
}
