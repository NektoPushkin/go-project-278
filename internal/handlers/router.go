package handlers

import (
	"database/sql"
	"log"
	"strings"
	"time"

	"np-shortcutter/internal/config"

	db "np-shortcutter/db/generated"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config, database *sql.DB) *gin.Engine {
	r := gin.New()

	if cfg.Sentry_DSN != "" {
		err := sentry.Init(sentry.ClientOptions{
			Dsn:              cfg.Sentry_DSN,
			Debug:            true,
			DataCollection:   &sentry.DataCollection{},
			EnableTracing:    true,
			TracesSampleRate: 1.0,
		})
		if err != nil {
			log.Fatalf("sentry.Init: %s", err)
		}
		defer sentry.Flush(2 * time.Second)
	}

	r.Use(
		func(c *gin.Context) {
			c.Set("baseUrl", strings.TrimRight(cfg.Url, "/")+"/r/")
			c.Next()
		})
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

	queries := db.New(database)
	h := NewShortHandler(queries, cfg.Url)

	shortener := r.Group("/api/links")

	h.Register(shortener)

	r.NoRoute(notFound)

	return r
}
