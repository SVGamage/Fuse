package main

import (
	"log"
	"net/http"

	"github.com/SVGamage/Fuse/framework"
)

func main() {
	app := framework.New()

	app.Get("/", func(c *framework.Context) error {
		return c.Text(http.StatusOK, "hello from Fuse")
	})

	log.Println("basic example listening on :8080")
	if err := http.ListenAndServe(":8080", app); err != nil {
		log.Fatal(err)
	}
}
