package main

import (
	"fmt"
	"log"

	"np-shortcutter/internal/config"
	"np-shortcutter/internal/handler"
)

func main() {
	cfg := config.MustLoad()
	r := handler.SetupRouter(cfg)
	log.Fatal(r.Run(fmt.Sprintf(":%s", cfg.Port)))
}
