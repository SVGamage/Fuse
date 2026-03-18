package main

import (
	"log"
	"net/http"
	"time"

	fuse "github.com/SVGamage/Fuse"
)

func main() {
	app := fuse.New()

	app.Use(
		fuse.Logger(),
		fuse.RequestID(),
		fuse.CORS(fuse.CORSOptions{AllowOrigins: []string{"*"}}),
		fuse.Timeout(2*time.Second),
	)

	app.Get("/", func(c *fuse.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":     "ok",
			"request_id": c.Header(fuse.RequestIDHeader),
		})
	})

	log.Println("middleware example listening on :8082")
	if err := fuse.ServeGraceful(":8082", app, 10*time.Second); err != nil {
		log.Fatal(err)
	}
}
