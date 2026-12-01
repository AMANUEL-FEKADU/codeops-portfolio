package main

import (
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Amanuel-Fekadu/codeops-portfolio/Module04/addis-eats-api/internal/menu"
	"github.com/Amanuel-Fekadu/codeops-portfolio/Module04/addis-eats-api/internal/order"
)

const version = "1.0.0"

type config struct {
	addr    string
	env     string
	origins []string // allowed CORS origins, from CORS_ORIGINS
}

type application struct {
	config config
	logger *slog.Logger
	dishes menu.DishReader
	orders order.OrderStore
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// @title Addis Eats API
// @version 1.0
// @description Food delivery API for Addis Ababa.
// @host localhost:8080
// @BasePath /
func main() {
	cfg := config{
		addr: getEnv("API_ADDR", ":8080"),
		env:  getEnv("ENV", "development"),
	}
	for _, o := range strings.Split(getEnv("CORS_ORIGINS", "http://localhost:3000"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			cfg.origins = append(cfg.origins, o)
		}
	}

	// text for a human in development, JSON for a machine everywhere else
	var handler slog.Handler
	if cfg.env == "development" {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	logger := slog.New(handler)

	store := menu.NewMemoryStore()
	app := &application{
		config: cfg,
		logger: logger,
		dishes: store,
		orders: order.NewMemoryStore(store),
	}

	srv := &http.Server{
		Addr:         cfg.addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	logger.Info("starting server", "addr", cfg.addr, "env", cfg.env, "version", version)
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("server failed", "err", err)
		os.Exit(1)
	}
}