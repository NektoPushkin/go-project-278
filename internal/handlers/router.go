package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strings"
	"time"

	"np-shortcutter/internal/config"

	db "np-shortcutter/db/generated"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config, database *sql.DB) *gin.Engine {
	r := gin.New()

	if err := r.SetTrustedProxies(cfg.TrustedProxyList()); err != nil {
		log.Fatal(err)
	}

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
		gin.Logger(),
		gin.Recovery(),
	)
	r.Use(
		sentrygin.New(sentrygin.Options{
			Repanic:         true,
			WaitForDelivery: false,
		}),
	)
	if origins := cfg.CORSOrigins(); len(origins) > 0 {
		r.Use(cors.New(cors.Config{
			AllowOrigins:  origins,
			AllowMethods:  []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
			AllowHeaders:  []string{"Content-Type"},
			ExposeHeaders: []string{"Content-Range"},
			MaxAge:        12 * time.Hour,
		}))
	}

	queries := db.New(database)
	h := NewShortHandler(queries, strings.TrimRight(cfg.Url, "/")+"/r/")

	shortener := r.Group("/api/links")
	h.Register(shortener)

	rh := NewRedirectHandler(queries)
	rh.Register(r)

	r.NoRoute(notFound)

	return r
}
