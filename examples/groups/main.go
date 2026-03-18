package main

import (
	"log"
	"net/http"

	"github.com/SVGamage/Fuse/framework"
)

func main() {
	app := framework.New()

	api := app.Group("/api")
	v1 := api.Group("/v1")

	v1.Get("/users/{id}", func(c *framework.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"id": c.Param("id"),
		})
	})

	log.Println("groups example listening on :8081")
	if err := http.ListenAndServe(":8081", app); err != nil {
		log.Fatal(err)
	}
}
