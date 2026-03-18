package main

import (
	"log"
	"net/http"
	"time"

	fuse "github.com/SVGamage/Fuse"
)

func main() {
	app := fuse.New()

	api := app.Group("/api")
	v1 := api.Group("/v1")

	v1.Get("/users/{id}", func(c *fuse.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"id": c.Param("id"),
		})
	})

	log.Println("groups example listening on :8081")
	if err := fuse.ServeGraceful(":8081", app, 10*time.Second); err != nil {
		log.Fatal(err)
	}
}
