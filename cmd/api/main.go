package main

import (
	"log"

	"np-shortcutter/internal/config"
	"np-shortcutter/internal/handler"
)

func main() {
	cfg := config.MustLoad()
	r := handler.SetupRouter(cfg)
	log.Fatal(r.Run(":" + cfg.Port))
}
