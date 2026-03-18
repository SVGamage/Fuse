package main

import (
	"log"
	"net/http"
	"time"

	"github.com/SVGamage/Fuse/framework"
)

func main() {
	app := framework.New()

	app.Use(
		framework.Logger(),
		framework.RequestID(),
		framework.CORS(framework.CORSOptions{AllowOrigins: []string{"*"}}),
		framework.Timeout(2*time.Second),
	)

	app.Get("/", func(c *framework.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":     "ok",
			"request_id": c.Header(framework.RequestIDHeader),
		})
	})

	log.Println("middleware example listening on :8082")
	if err := http.ListenAndServe(":8082", app); err != nil {
		log.Fatal(err)
	}
}
