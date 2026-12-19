package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"np-shortcutter/internal/config"
	"np-shortcutter/internal/handlers"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.MustLoad()

	// Подключение к базе данных
	db, err := sql.Open("postgresql", cfg.DBConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer func() { _ = db.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	r := handlers.SetupRouter(cfg, db)
	return r.Run(":" + cfg.Port)
}
