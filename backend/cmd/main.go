package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"github.com/nick98anderson/portfolio-webapp/backend/env"
)

func main() {
	godotenv.Load()
	ctx := context.Background()
	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost user=postgres password=postgres dbname=portfolio sslmode=disable"),
		},
		token: env.GetString("ADMIN_TOKEN", ""),
	}

	if cfg.token == "" {
		slog.Error("ADMIN_TOKEN is not set")
		os.Exit(1)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	// Database
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	logger.Info("connected to database", "host", conn.Config().Host)
	api := application{
		config: cfg,
		db:     conn,
	}
	slog.SetDefault(logger)

	if err := api.run(api.mount()); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)

	}

}
