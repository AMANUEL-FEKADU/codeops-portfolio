package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/auth"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/menu"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/order"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/storage"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/user"
)

// application is the composition root holding shared dependencies (Day 54, 55, 70).
type application struct {
	cfg     config
	logger  *log.Logger
	auth    *auth.Auth
	users   user.Store
	refresh auth.RefreshStore
	dishes  menu.Store
	orders  order.Store
	files   storage.Store
	global  *clientLimiter
	loginRL *clientLimiter
	dummy   []byte
}

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	cfg, err := loadConfig()
	if err != nil {
		logger.Fatalf("config error: %v", err)
	}

	tokenAuth, err := auth.New(cfg.JWTSecret)
	if err != nil {
		logger.Fatalf("auth init failed: %v", err)
	}

	fileStore, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		logger.Fatalf("storage init failed: %v", err)
	}

	dummyHash, err := user.HashPassword("dummy-password-for-constant-time-login")
	if err != nil {
		logger.Fatalf("dummy hash failed: %v", err)
	}

	userStore := user.NewMemoryStore()
	dishStore := menu.NewMemoryStore()
	orderStore := order.NewMemoryStore()
	refreshStore := auth.NewMemoryRefreshStore()

	if cfg.Env == "development" {
		ctx := context.Background()
		if err := user.Seed(ctx, userStore); err != nil {
			logger.Fatalf("seed users failed: %v", err)
		}
		if err := menu.Seed(ctx, dishStore); err != nil {
			logger.Fatalf("seed menu failed: %v", err)
		}
		if err := order.Seed(ctx, orderStore); err != nil {
			logger.Fatalf("seed orders failed: %v", err)
		}
	}

	app := &application{
		cfg:     cfg,
		logger:  logger,
		auth:    tokenAuth,
		users:   userStore,
		refresh: refreshStore,
		dishes:  dishStore,
		orders:  orderStore,
		files:   fileStore,
		global:  newClientLimiter(2, 4),
		loginRL: newClientLimiter(5.0/60.0, 5),
		dummy:   dummyHash,
	}
	go app.global.sweep()
	go app.loginRL.sweep()

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	logger.Printf("addis-eats-api listening on :%s (env=%s)", cfg.Port, cfg.Env)
	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
