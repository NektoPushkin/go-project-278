package main

import (
	"log"
	"net/http"

	"np-shortcutter/internal/config"

	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	r := gin.New()

	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	return r
}

func main() {
	cfg := config.MustLoad()
	r := setupRouter()
	log.Fatal(r.Run(cfg.Port))
}
