package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"np-shortcutter/internal/config"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"
)

func setupRouter(cfg *config.Config) *gin.Engine {
	r := gin.New()

	if cfg.Sentry_DSN != "" {
		err := sentry.Init(sentry.ClientOptions{
			Dsn:              cfg.Sentry_DSN,
			Debug:            true,
			SendDefaultPII:   true,
			EnableTracing:    true,
			TracesSampleRate: 1.0,
		})
		if err != nil {
			log.Fatalf("sentry.Init: %s", err)
		}
		defer sentry.Flush(2 * time.Second)
	}

	r.Use(
		gin.Logger(),
		gin.Recovery(),
	)
	r.Use(
		sentrygin.New(sentrygin.Options{
			Repanic:         true,
			WaitForDelivery: false,
		}),
	)

	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	r.GET("/debug/panic", func(c *gin.Context) {
		panic("test sentry")
	})

	return r
}

func main() {
	cfg := config.MustLoad()
	r := setupRouter(cfg)
	log.Fatal(r.Run(fmt.Sprintf(":%s", cfg.Port)))
}
