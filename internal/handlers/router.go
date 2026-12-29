package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strings"
	"time"

	"np-shortcutter/internal/config"

	db "np-shortcutter/db/generated"

	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config, database *sql.DB) *gin.Engine {
	r := gin.New()

	// Реальный IP клиента (c.ClientIP()) берём из заголовка доверенной платформы.
	r.TrustedPlatform = cfg.TrustedPlatform

	if err := r.SetTrustedProxies(cfg.TrustedProxyList()); err != nil {
		log.Printf("invalid TRUSTED_PROXIES %q: %v; proxy trust disabled", cfg.TrustedProxies, err)
		if resetErr := r.SetTrustedProxies(nil); resetErr != nil {
			log.Printf("reset trusted proxies: %v", resetErr)
		}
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

	r.GET("/ping", func(ctx *gin.Context) { ctx.String(http.StatusOK, "pong") })

	queries := db.New(database)
	h := NewShortHandler(queries, strings.TrimRight(cfg.Url, "/")+"/r/")

	shortener := r.Group("/api/links")
	h.Register(shortener)

	rh := NewRedirectHandler(queries)
	rh.Register(r)

	r.NoRoute(notFound)

	return r
}
